// Vägen till kvällen. Sidorna anropar
// fraga() för förfrågningar och oppnaKanal() för anslutningen, och vägen
// är en av tre:
//
// - Med den lokala servern (Go-programmet) går det över vanliga
//   förfrågningar och en websocket på /ws.
// - Som sida (bygget för Pages, verktyg/bygg-sida.sh) körs kvällen i
//   spelledarens flik, skalet (skal.ts). I spelledarens egen webbläsare går
//   allt över en BroadcastChannel.
// - Från länken med rumskoden (#rum=…&nyckel=…) går allt över WebRTC till
//   skalet (rtc.ts).
//
// Meddelandena till och från skalet är desamma över BroadcastChannel och
// WebRTC. Kanalen tar dessutom hand om det grunden gör åt alla spel: den
// skickar platsnyckeln när den ansluter, sparar den nyckel den får,
// ansluter igen när anslutningen bryts, och slutar när kvällen är stängd
// eller en annan flik har tagit platsen.
import { rum as rtcRum, type Meddelande as RtcMeddelande, type Rum } from "./rtc";

export type Meddelande = { t: string; [k: string]: unknown };

// Lage är hur det står till med anslutningen.
export type Lage =
  | "ansluter" // första gången, eller igen efter att den bröts
  | "letar" // med länken: skalet har inte hörts på några sekunder
  | "hittar_inte" // med länken: skalet har inte hörts på länge
  | "ansluten"
  | "tappad" // bröts; försöker igen
  | "stangd" // kvällen är stängd
  | "annanflik"; // en annan flik har tagit platsen

export type Kanal = {
  skicka(m: Meddelande): void;
  // taTillbaka ansluter igen efter annanflik och tar platsen tillbaka.
  taTillbaka(): void;
};

export type Kanalval = {
  // titta ansluter som åskådare, utan att ta en plats.
  titta?: boolean;
  vidMeddelande(m: Meddelande): void;
  vidLage(l: Lage): void;
};

// Installning är det spelet ger grunden innan något annat: sitt namn och
// reläerna (natet.json i spelets data).
export type Installning = { app: string; relaer: string[] };

let inst: Installning = { app: "grund", relaer: [] };

// stallIn ger grunden spelets namn och reläerna. Anropas först.
export function stallIn(i: Installning): void {
  inst = i;
}

// sida är sant när sidorna är byggda som en sida, utan servern.
export const sida = import.meta.env.MODE === "sida";

const lank = new URLSearchParams(location.hash.slice(1));
// fjarr är sant när sidan har öppnats med länken.
export const fjarr = sida && !!(lank.get("rum") && lank.get("nyckel"));

// bas är mappen sidorna ligger i, så att två spel på samma värd inte hör
// varandra.
export const bas = new URL(".", location.href).pathname;

// rummet är vilken kväll sidan hör till. Platsnyckeln sparas per rum, så
// att två kvällar aldrig blandas ihop.
function rummet(): string {
  if (fjarr) return "rum:" + lank.get("rum");
  if (sida) return "skal:" + bas;
  return "lokal:" + location.host;
}

function nyckelNamn(): string {
  return inst.app + "-plats:" + rummet();
}

// lasNyckel ger platsnyckeln: flikens egen ur sessionStorage, som alltid
// tar tillbaka platsen, eller annars webbläsarens senaste ur localStorage,
// som bara ger platsen om ingen annan flik sitter där (grund/kvall.go).
function lasNyckel(): { nyckel: string; egen: boolean } {
  try {
    const egen = sessionStorage.getItem(nyckelNamn());
    if (egen) return { nyckel: egen, egen: true };
    return { nyckel: localStorage.getItem(nyckelNamn()) || "", egen: false };
  } catch {
    return { nyckel: "", egen: false };
  }
}

function sparaNyckel(nyckel: string): void {
  for (const lager of [sessionStorage, localStorage]) {
    try {
      lager.setItem(nyckelNamn(), nyckel);
    } catch {
      // utan lagring får sidan en ny plats nästa gång
    }
  }
}

// Sockel är det kanalen behöver av en anslutning: en websocket, eller en
// anslutning genom skalet.
type Sockel = {
  oppen(): boolean;
  send(text: string): void;
  close(): void;
  onopen: (() => void) | null;
  onmessage: ((text: string) => void) | null;
  onclose: (() => void) | null;
};

function websocket(): Sockel {
  const ws = new WebSocket((location.protocol === "https:" ? "wss://" : "ws://") + location.host + "/ws");
  const s: Sockel = {
    oppen: () => ws.readyState === WebSocket.OPEN,
    send: (text) => ws.send(text),
    close: () => ws.close(),
    onopen: null,
    onmessage: null,
    onclose: null,
  };
  ws.onopen = () => s.onopen?.();
  ws.onmessage = (ev) => s.onmessage?.(String(ev.data));
  ws.onclose = () => s.onclose?.();
  return s;
}

// --- Vägen till skalet ------------------------------------------------

type Vantande = { klar: (r: Response) => void; fel: (e: Error) => void; timer: number };

// Skalvag är vägen till skalet, över BroadcastChannel eller WebRTC.
class Skalvag {
  private jag = Math.random().toString(36).slice(2) + Date.now().toString(36);
  private hort = false; // skalet har hörts
  private senastHort = 0;
  private vantar: (() => void)[] = []; // det som väntar på att skalet ska höras
  private fragor = new Map<number, Vantande>();
  private sockar = new Map<string, Skalsockel>();
  private nasta = 1;
  private post: (m: RtcMeddelande) => void;
  private sokare = new Set<(l: Lage) => void>();
  private sokTimers: number[] = [];

  constructor() {
    if (fjarr) {
      let rum: Rum | null = null;
      let skalet = ""; // skalets flik bland dem i rummet
      const ko: RtcMeddelande[] = [];
      this.post = (m) => {
        if (rum && skalet) rum.skicka(m, skalet);
        else ko.push(m);
      };
      rum = rtcRum(lank.get("rum")!, lank.get("nyckel")!, inst);
      rum.vidMeddelande((m, fran) => {
        if (m.typ === "har" || m.typ === "lever") {
          if (skalet !== fran) {
            skalet = fran;
            for (const q of ko.splice(0)) rum!.skicka(q, skalet);
          }
        } else if (fran !== skalet) {
          return; // bara skalet svarar
        }
        this.ta(m);
      });
      rum.vidNy((vem) => rum!.skicka({ typ: "finns", fran: this.jag }, vem));
      rum.vidBorta((vem) => {
        if (vem !== skalet) return;
        skalet = "";
        this.borta();
      });
      window.addEventListener("pagehide", () => rum!.lamna());
      this.soker();
    } else {
      const kanal = new BroadcastChannel(inst.app + ":" + bas);
      kanal.onmessage = (ev) => {
        const m = ev.data;
        // Det som sidorna skickar till skalet har fran; det skalet skickar
        // har det inte.
        if (!m || typeof m !== "object" || m.fran) return;
        if (m.till && m.till !== this.jag) return;
        this.ta(m);
      };
      this.post = (m) => kanal.postMessage(m);
      this.post({ typ: "finns", fran: this.jag });
    }

    // Skalet säger då och då att det lever. Hörs det inte på länge är
    // det stängt.
    setInterval(() => {
      if (this.sockar.size) this.post({ typ: "lever", fran: this.jag });
      if (this.hort && Date.now() - this.senastHort > 10000) this.borta();
    }, 3000);

    // Sidan stängs eller byts: säg till skalet direkt, så att platsen
    // inte står kvar som ansluten.
    window.addEventListener("pagehide", () => {
      for (const s of this.sockar.values()) this.post({ typ: "stang", conn: s.id, fran: this.jag });
    });
  }

  // harHort är sant när skalet har hörts.
  harHort(): boolean {
    return this.hort;
  }

  vidSok(fn: (l: Lage) => void): void {
    this.sokare.add(fn);
  }

  private soker(): void {
    for (const id of this.sokTimers) clearTimeout(id);
    const sag = (l: Lage) => !this.hort && this.sokare.forEach((fn) => fn(l));
    this.sokTimers = [window.setTimeout(() => sag("letar"), 3000), window.setTimeout(() => sag("hittar_inte"), 30000)];
  }

  private ta(m: RtcMeddelande): void {
    if (m.typ === "har" || m.typ === "lever") {
      this.senastHort = Date.now();
      if (!this.hort) {
        this.hort = true;
        for (const fn of this.vantar.splice(0)) fn();
      }
      return;
    }
    if (m.typ === "borta") {
      this.borta();
      return;
    }
    if (m.typ === "svar") {
      const v = this.fragor.get(m.id as number);
      if (!v) return;
      this.fragor.delete(m.id as number);
      clearTimeout(v.timer);
      const tom = m.status === 204 || m.status === 205 || m.status === 304;
      const huvud: Record<string, string> = m.innehall ? { "Content-Type": String(m.innehall) } : {};
      v.klar(new Response(tom ? null : String(m.kropp ?? ""), { status: Number(m.status), headers: huvud }));
      return;
    }
    const s = this.sockar.get(String(m.conn));
    if (!s) return;
    if (m.typ === "oppen") s.oppnad();
    else if (m.typ === "fran") s.fick(String(m.data));
    else if (m.typ === "stangd") s.stangd();
  }

  // borta: skalet är borta. Anslutningarna bryts, så att sidan försöker
  // igen.
  private borta(): void {
    if (!this.hort) return;
    this.hort = false;
    for (const s of this.sockar.values()) s.stangd();
    if (fjarr) this.soker();
  }

  // narHort kör fn när skalet hörs, direkt om det redan har hörts.
  narHort(fn: () => void): void {
    if (this.hort) fn();
    else this.vantar.push(fn);
  }

  fraga(vag: string, init: RequestInit = {}): Promise<Response> {
    const huvud: Record<string, string> = {};
    new Headers(init.headers || {}).forEach((v, k) => (huvud[k] = v));
    const id = this.nasta++;
    return new Promise((klar, fel) => {
      const misslyckas = () => {
        this.fragor.delete(id);
        fel(new TypeError("skalet svarar inte"));
      };
      // Med länken får skalet längre tid på sig att hittas första gången.
      const v: Vantande = { klar, fel, timer: window.setTimeout(misslyckas, fjarr ? 60000 : 10000) };
      this.fragor.set(id, v);
      this.narHort(() => {
        if (!this.fragor.has(id)) return;
        clearTimeout(v.timer);
        v.timer = window.setTimeout(misslyckas, 10000);
        this.post({
          typ: "fraga", id, fran: this.jag, metod: (init.method || "GET").toUpperCase(), vag,
          huvud, kropp: typeof init.body === "string" ? init.body : "",
        });
      });
    });
  }

  sockel(): Sockel {
    const s = new Skalsockel(this.jag + "-" + this.nasta++, this.post, (id) => this.sockar.delete(id));
    this.sockar.set(s.id, s);
    this.narHort(() => s.oppna());
    return s;
  }
}

// Skalsockel är en anslutning genom skalet, som ser ut som en websocket.
class Skalsockel implements Sockel {
  onopen: (() => void) | null = null;
  onmessage: ((text: string) => void) | null = null;
  onclose: (() => void) | null = null;
  private lage = 0; // 0 ansluter, 1 öppen, 3 stängd
  private timer = 0;

  constructor(
    readonly id: string,
    private post: (m: RtcMeddelande) => void,
    private glom: (id: string) => void,
  ) {}

  oppen(): boolean {
    return this.lage === 1;
  }

  oppna(): void {
    if (this.lage !== 0) return;
    this.post({ typ: "oppna", conn: this.id, fran: this.fran() });
    this.timer = window.setTimeout(() => this.stangd(), fjarr ? 15000 : 5000);
  }

  private fran(): string {
    return this.id.split("-")[0];
  }

  send(text: string): void {
    if (this.lage === 1) this.post({ typ: "till", conn: this.id, fran: this.fran(), data: text });
  }

  close(): void {
    if (this.lage === 3) return;
    this.post({ typ: "stang", conn: this.id, fran: this.fran() });
    this.stangd();
  }

  oppnad(): void {
    if (this.lage !== 0) return;
    clearTimeout(this.timer);
    this.lage = 1;
    this.onopen?.();
  }

  fick(text: string): void {
    if (this.lage === 1) this.onmessage?.(text);
  }

  stangd(): void {
    if (this.lage === 3) return;
    clearTimeout(this.timer);
    this.lage = 3;
    this.glom(this.id);
    this.onclose?.();
  }
}

let skalvag: Skalvag | null = null;
function vag(): Skalvag {
  skalvag ??= new Skalvag();
  return skalvag;
}

// --- Det sidorna använder -------------------------------------------

// fraga gör en förfrågan till kvällen.
export function fraga(vagen: string, init?: RequestInit): Promise<Response> {
  if (sida) return vag().fraga(vagen, init);
  return fetch(vagen, { cache: "no-store", ...init });
}

// atgard gör något spelledaren väljer, med huvudet som kvällen kräver
// (grund.Atgard).
export function atgard(vagen: string, kropp?: unknown): Promise<Response> {
  return fraga(vagen, {
    method: "POST",
    headers: { "X-Spelledare": "1", "Content-Type": "application/json" },
    body: kropp === undefined ? "" : JSON.stringify(kropp),
  });
}

// tillSkalet skickar spelledaren som öppnar sidan utan länk, och utan att
// skalet är öppet i webbläsaren, till skalet. Anropas av spelarsidan.
export function tillSkalet(skalsida: string): void {
  if (!sida || fjarr || window.top !== window) return;
  vag();
  setTimeout(() => {
    if (!vag().harHort()) location.replace(bas + skalsida + location.search + location.hash);
  }, 1200);
}

// oppnaKanal ansluter till kvällen och håller anslutningen uppe.
export function oppnaKanal(val: Kanalval): Kanal {
  let s: Sockel | null = null;
  let slut = false; // kvällen stängd eller annan flik: anslut inte igen
  let vantan = 500;
  let timer = 0;

  if (sida) vag().vidSok((l) => s && !s.oppen() && val.vidLage(l));

  const anslut = () => {
    clearTimeout(timer);
    val.vidLage("ansluter");
    const ny = sida ? vag().sockel() : websocket();
    s = ny;
    ny.onopen = () => {
      vantan = 500;
      ny.send(JSON.stringify(val.titta ? { t: "anslut", titta: true } : { t: "anslut", ...lasNyckel() }));
      val.vidLage("ansluten");
    };
    ny.onmessage = (text) => {
      let m: Meddelande;
      try {
        m = JSON.parse(text);
      } catch {
        return;
      }
      if (!m || typeof m.t !== "string") return;
      if (m.t === "plats" && typeof m.nyckel === "string") sparaNyckel(m.nyckel);
      if (m.t === "stangt") {
        slut = true;
        val.vidLage("stangd");
      }
      if (m.t === "annanflik") {
        slut = true;
        ny.close();
        val.vidLage("annanflik");
      }
      val.vidMeddelande(m);
    };
    ny.onclose = () => {
      if (s !== ny) return;
      s = null;
      if (slut) return;
      val.vidLage("tappad");
      timer = window.setTimeout(anslut, vantan);
      vantan = Math.min(5000, vantan * 2);
    };
  };

  window.addEventListener("pagehide", () => {
    slut = true;
    s?.close();
  });
  anslut();

  return {
    skicka(m) {
      if (s && s.oppen()) s.send(JSON.stringify(m));
    },
    taTillbaka() {
      slut = false;
      anslut();
    },
  };
}
