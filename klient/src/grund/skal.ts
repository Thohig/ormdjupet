// Skalet: spelledarens flik när spelet kommer som en sida. Det
// kör kvällen, spelet byggt till WebAssembly, i en Web Worker
// (arbetare.ts) och för vidare det som sidorna skickar (natet.ts) dit och
// tillbaka: från sidorna i den här webbläsaren över en BroadcastChannel,
// och från spelarna som kommer med länken över WebRTC (rtc.ts) i ett rum
// med en egen rumskod.
//
// Sidorna visas i en ram. Ramen kan byta sida fritt; skalet och kvällen
// ligger kvar så länge fliken är öppen.
//
// Kvällen sparar en ögonblicksbild varje gång något ändras, och skalet
// lägger den i sessionStorage tillsammans med rumskoden. Laddas fliken om
// startar kvällen från bilden, i samma rum med samma länk, och spelarnas
// sidor hittar skalet igen och tar tillbaka sina platser. sessionStorage
// hör till fliken, så en ny flik får en ny kväll. Stäng kvällen tömmer
// bilden och rumskoden.
import { rum as rtcRum, slump, type Meddelande, type Rum } from "./rtc";
import Arbetare from "./arbetare?worker";

export type Skalval = {
  app: string; // spelets namn: kanalen, rummet och lagringen
  relaer: string[];
  wasm: string; // spelet byggt till WebAssembly, bredvid sidorna
  forsta: string; // sidan ramen visar först, till exempel värdsidan
  installningar: string; // nyckeln spelets inställningar sparas under
  // utanRum öppnar inget rum för spelare med länken: spelet är för en,
  // och nätet står oanvänt.
  utanRum?: boolean;
  // texter är skalets egna texter innan kvällen har startat: vaknar,
  // fel ({fel}), redan, stangt och igen.
  texter: Record<string, string>;
  // textvag och textnycklar säger var skalet hämtar sina texter på
  // kvällens språk när kvällen har startat, och vad de heter där.
  textvag: string;
  textnycklar: Record<string, string>;
};

type Anslutning = { fran: string; svara: (m: Meddelande) => void };

export function startaSkal(val: Skalval): void {
  const $ = (id: string) => document.getElementById(id)!;
  const ram = $("sida") as HTMLIFrameElement;
  const bas = new URL(".", location.href).pathname;
  const kanal = new BroadcastChannel(val.app + ":" + bas);
  const anslutningar = new Map<string, Anslutning>();
  const hord = new Map<string, number>(); // sidor: fran -> senast hörd
  let rum: Rum | null = null; // rummet för spelarna som kommer med länken
  let redo = false;
  let stangt = false;
  let arbetare: Worker | null = null;
  const svar = new Map<number, (status: number, typ: string, kropp: string) => void>();
  let nastaFraga = 1;

  const rumsnamn = val.app + "-rum";
  const bildnamn = val.app + "-bild";
  const ramnamn = val.app + "-ram"; // sidan ramen visar, så att den visas igen efter en omladdning

  // Rumskoden och nyckeln i länken. De gäller så länge fliken är öppen,
  // också om den laddas om, men en ny flik får en ny länk.
  const lank = (() => {
    const namn = rumsnamn;
    try {
      const sparad = JSON.parse(sessionStorage.getItem(namn) || "null");
      if (sparad && sparad.kod && sparad.nyckel) return sparad as { kod: string; nyckel: string };
    } catch {
      // en ny länk
    }
    const ny = { kod: slump(20), nyckel: slump(20) };
    try {
      sessionStorage.setItem(namn, JSON.stringify(ny));
    } catch {
      // länken gäller bara tills fliken laddas om
    }
    return ny;
  })();

  const text = (key: string, fel = "") => (val.texter[key] || key).split("{fel}").join(fel);

  function visa(key: string, fel = "", igen = false) {
    $("skal").hidden = false;
    ram.hidden = true;
    $("skalText").textContent = text(key, fel);
    $("skalIgen").hidden = !igen;
  }
  $("skalIgen").onclick = () => location.reload();
  $("skalIgen").textContent = text("igen");

  // Kvällen stänger med fliken. Fråga först, så att det inte händer av
  // misstag.
  window.addEventListener("beforeunload", (ev) => {
    if (!redo || stangt) return;
    ev.preventDefault();
    ev.returnValue = "";
  });
  window.addEventListener("pagehide", () => {
    kanal.postMessage({ typ: "borta" });
    if (rum) {
      rum.skicka({ typ: "borta" });
      rum.lamna();
    }
  });

  const kvallen = {
    fraga(metod: string, vag: string, huvud: Record<string, string>, kropp: string, klar: (s: number, t: string, k: string) => void, lokal: boolean) {
      const id = nastaFraga++;
      svar.set(id, klar);
      arbetare?.postMessage({ typ: "fraga", id, metod, vag, huvud, kropp, lokal });
    },
    anslut: (id: string, lokal: boolean) => arbetare?.postMessage({ typ: "anslut", id, lokal }),
    taEmot: (id: string, data: string) => arbetare?.postMessage({ typ: "taEmot", id, text: data }),
    kopplaNer: (id: string) => arbetare?.postMessage({ typ: "kopplaNer", id }),
  };

  // Det som kvällen säger (grund/wasm genom arbetare.ts).
  function franKvallen(m: Record<string, unknown>) {
    switch (m.typ) {
      case "skickar": {
        const a = anslutningar.get(String(m.id));
        if (a) a.svara({ typ: "fran", till: a.fran, conn: m.id, data: m.text });
        break;
      }
      case "kopplarNer":
        bortkopplad(String(m.id));
        break;
      case "ansluten":
        if (!m.ok) bortkopplad(String(m.id));
        break;
      case "svar": {
        const klar = svar.get(m.id as number);
        svar.delete(m.id as number);
        klar?.(Number(m.status), String(m.innehall ?? ""), String(m.kropp ?? ""));
        break;
      }
      case "puls":
        puls();
        break;
      case "bild":
        if (stangt) break;
        try {
          sessionStorage.setItem(bildnamn, String(m.bild));
        } catch {
          // bilden är för stor eller lagringen avstängd: en omladdning
          // stänger då kvällen, som förut
        }
        break;
      case "spara":
        try {
          localStorage.setItem(String(m.nyckel), String(m.varde));
        } catch {
          // inställningarna sparas inte till nästa gång
        }
        break;
      case "redo":
        kvallenRedo();
        break;
      case "stangd":
        stangt = true;
        // En stängd kväll ska inte komma tillbaka: nästa gång blir det en
        // ny kväll med en ny länk.
        try {
          sessionStorage.removeItem(bildnamn);
          sessionStorage.removeItem(rumsnamn);
          sessionStorage.removeItem(ramnamn);
        } catch {
          // inget att ta bort
        }
        kanal.postMessage({ typ: "borta" });
        rum?.skicka({ typ: "borta" });
        visa("stangt", "", true);
        break;
      case "fel":
        misslyckades(String(m.fel));
        break;
    }
  }

  function bortkopplad(id: string) {
    const a = anslutningar.get(id);
    if (!a) return;
    anslutningar.delete(id);
    a.svara({ typ: "stangd", till: a.fran, conn: id });
  }

  function misslyckades(fel: string) {
    stangt = true;
    visa("fel", fel, true);
  }

  function kvallenRedo() {
    redo = true;
    kanal.postMessage({ typ: "har" });
    if (!val.utanRum) oppnaRummet();
    // Skalets egna texter på kvällens språk.
    kvallen.fraga("GET", val.textvag, {}, "", (status, _typ, kropp) => {
      if (status !== 200) return;
      try {
        const texter = JSON.parse(kropp).texter as Record<string, string>;
        for (const [kort, nyckel] of Object.entries(val.textnycklar)) {
          if (texter[nyckel]) val.texter[kort] = texter[nyckel];
        }
        $("skalIgen").textContent = text("igen");
      } catch {
        // de svenska texterna står kvar
      }
    }, true);
    // Efter en omladdning visar ramen sidan den visade, så att spelledaren
    // som spelade kommer tillbaka till sin plats.
    let sida = "./" + val.forsta + location.search;
    try {
      sida = sessionStorage.getItem(ramnamn) || sida;
    } catch {
      // värdsidan
    }
    ram.src = sida;
    ram.hidden = false;
    $("skal").hidden = true;
  }

  // Fliken får sidans titel, så att den känns igen bland flikarna, och
  // skalet kommer ihåg vilken sida ramen visar. Det sker direkt när ramen
  // har laddat en ny sida, så att en omladdning strax efter Gå in själv
  // visar spelarsidan, och varje sekund för det som ändras i sidan.
  const minns = () => {
    try {
      const titel = ram.contentDocument?.title;
      if (titel && !stangt) document.title = titel;
      const plats = ram.contentWindow?.location;
      if (redo && !stangt && plats && plats.origin === location.origin) {
        sessionStorage.setItem(ramnamn, plats.pathname + plats.search + plats.hash);
      }
    } catch {
      // ramen visar en sida från en annan värd, eller lagringen är avstängd
    }
  };
  ram.addEventListener("load", minns);
  setInterval(minns, 1000);

  // hantera tar emot ett meddelande från en sida. svara skickar tillbaka
  // till den. lokal är sant för sidorna i den här webbläsaren, som är
  // spelledarens.
  function hantera(m: Meddelande, svara: (m: Meddelande) => void, lokal: boolean) {
    if (!redo || stangt || !m || typeof m !== "object" || !m.fran) return;
    const fran = String(m.fran);
    hord.set(fran, Date.now());
    const egen = (id: string) => anslutningar.get(id)?.fran === fran;
    switch (m.typ) {
      case "finns":
        svara({ typ: "har" });
        break;
      case "fraga":
        kvallen.fraga(String(m.metod), String(m.vag), (m.huvud as Record<string, string>) || {}, String(m.kropp || ""),
          (status, typ, kropp) => svara({ typ: "svar", till: fran, id: m.id, status, innehall: typ, kropp }), lokal);
        break;
      case "oppna": {
        const id = String(m.conn);
        if (anslutningar.has(id) && !egen(id)) return;
        // Anslutningen är öppen direkt, så att inget av det kvällen
        // skickar kommer fram före. Går den inte att öppna stängs den strax.
        anslutningar.set(id, { fran, svara });
        svara({ typ: "oppen", till: fran, conn: id });
        kvallen.anslut(id, lokal);
        break;
      }
      case "till":
        if (egen(String(m.conn))) kvallen.taEmot(String(m.conn), String(m.data));
        break;
      case "stang":
        if (egen(String(m.conn))) kvallen.kopplaNer(String(m.conn));
        break;
    }
  }

  kanal.onmessage = (ev) => hantera(ev.data, (s) => kanal.postMessage(s), true);

  // Spelarna som kommer med länken. Varje deltagare i rummet räknas som en
  // egen sida, vad sidan än säger om sig själv, och är aldrig lokal.
  function oppnaRummet() {
    const r = rtcRum(lank.kod, lank.nyckel, val);
    rum = r;
    r.vidMeddelande((m, vem) => {
      if (!m || typeof m !== "object") return;
      m.fran = vem;
      hantera(m, (s) => r.skicka(s, vem), false);
    });
    r.vidNy((vem) => redo && !stangt && r.skicka({ typ: "har" }, vem));
    r.vidBorta((vem) => {
      for (const [id, a] of anslutningar) if (a.fran === vem) kvallen.kopplaNer(id);
    });
  }

  // Säg då och då att kvällen lever, och släpp anslutningar från sidor som
  // inte har hörts av på länge (fliken stängdes utan att säga till).
  // Pulsen kommer från workern, vars timers inte saktas ner i en dold flik.
  function puls() {
    if (!redo || stangt) return;
    kanal.postMessage({ typ: "lever" });
    rum?.skicka({ typ: "lever" });
    const nu = Date.now();
    for (const [id, a] of anslutningar) {
      if (nu - (hord.get(a.fran) || 0) > 120000) kvallen.kopplaNer(id);
    }
  }

  function starta() {
    const sparat: Record<string, string> = {};
    try {
      const v = localStorage.getItem(val.installningar);
      if (v !== null) sparat[val.installningar] = v;
    } catch {
      // utan sparade inställningar
    }
    try {
      arbetare = new Arbetare();
    } catch (err) {
      misslyckades(String((err as Error)?.message || err));
      return;
    }
    arbetare.onmessage = (ev) => ev.data && typeof ev.data === "object" && franKvallen(ev.data);
    arbetare.onerror = (ev) => misslyckades(ev.message || "worker");
    let bild = "";
    try {
      bild = sessionStorage.getItem(bildnamn) || "";
    } catch {
      // en ny kväll
    }
    arbetare.postMessage({
      typ: "starta",
      lagring: sparat,
      bild,
      bas: new URL(".", location.href).href,
      wasm: val.wasm,
      version: __VERSION__,
      // Adressen på värdsidan är länken med rumskoden.
      adress: new URL(".", location.href).href + "#rum=" + lank.kod + "&nyckel=" + lank.nyckel,
    });
  }

  visa("vaknar");
  // Bara ett skal i taget i den här webbläsaren.
  if (navigator.locks) {
    navigator.locks.request(val.app + "-skal:" + bas, { ifAvailable: true }, (las) => {
      if (!las) {
        visa("redan", "", true);
        return;
      }
      starta();
      return new Promise(() => {}); // håll låset så länge fliken är öppen
    });
  } else {
    starta();
  }
}
