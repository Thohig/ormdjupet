// Den platta kartan: djupet ritat platt ovanifrån på en canvas
// (docs/generatorn.md). Kvällen skickar chunkarna nära den egna vandraren
// en gång var, som en bokstav per ruta, och var vandrarna står efter varje
// takt, med rutan före det senaste steget och takten då det togs. Här
// glider pricken från den rutan till den nya på takterna ett steg tar, och
// kameran följer den egna pricken och glider mjukt efter.
//
// Kartan snett ovanifrån, med three.js, kommer i steg 4 (docs/forslag.md).
import { ritaUtlagda } from "./utlagda";
import type { Dekorvy } from "./dekor";
import { platsfarg } from "./farger";
import type { Minne } from "./minne";

// Chunkvy är en chunk som kvällen skickar (chunkvy i lobby.go): en bokstav
// per ruta och facklorna med x och y i chunken och hållet de vetter åt.
export type Chunkvy = {
  cx: number;
  cy: number;
  sort: string;
  tema: string; // temat (teman.go), som avgör hur chunken ser ut
  dekor?: Dekorvy[]; // det som bara syns (klient/src/dekor.ts)
  plats?: { id: string; namn: string; x: number; y: number; w: number; h: number }; // landmärket (platser.go)
  uppgang?: Uppgangvy; // vägen upp i chunken (uppgangar.go)
  banor?: [number, number][]; // gruvbanans nedfart och ändstationer i chunken (banan.go)
  rutor: string;
  facklor: [number, number, number][];
  sett: string; // det man har sett i chunken, en bit per ruta i base64
  losa: [number, number][]; // släckta facklor på golvet
  kistor: [number, number, number][]; // kistorna: x och y i chunken, och guldet; de öppnade står i borta
};

// Uppgangvy är en väg upp i en chunk (ChunkUppgang i uppgangar.go): x och
// y i chunken, och sorten (trappan, repet eller rotterna).
export type Uppgangvy = { x: number; y: number; sort: string };

// Nattvy är natten (nattvy i natten.go): hur mycket som är kvar, när
// djupet dånade, hur länge kameran skakar och ljusschaktet.
export type Nattvy = { kvar: number; danat?: number; skakaMs?: number; schakt?: [number, number]; vaknat?: boolean };

// Varelsevy är en varelse man ser (varelsevy i varelser.go).
export type Varelsevy = {
  id: number;
  typ: string;
  x: number;
  y: number;
  franX: number;
  franY: number;
  steg: number;
  tps: number; // takter per steg
  liv: number;
  max: number;
  slag: number;
  traffad: number;
  dog?: number; // takten då den dog
  syssla?: string; // det den gör medan den inte jagar: sover, ater, vaktar eller slacker (lever.go)
  slass?: number; // fienden den slåss med (slagsmal.go)
  jagar?: boolean; // den jagar vandraren (docs/ljudet.md)
};

// Djurvy är ett djur man ser (djuren.go): råttor, fladdermöss, kräftor och
// maskar, som flyr från facklan.
export type Djurvy = { id: number; typ: string; x: number; y: number; franX: number; franY: number; steg: number; tps: number; flyger?: boolean };

// Brukvy är något vandraren har lagt ut, en eld eller ett bete
// (bruket.go): sorten, rutan och kritans håll.
export type Brukvy = { sort: string; x: number; y: number; hall?: string };

// Framlingvy är en främling man ser (framlingar.go).
export type Framlingvy = { typ: string; sort: string; x: number; y: number };

// Uppsattvy är en fackla en vandrare har satt upp på en mur (sparen.go).
export type Uppsattvy = { x: number; y: number; hall: number; tand?: boolean };

// Fallvy är en fälla man känner till (fallvy i fallor.go).
export type Fallvy = { x: number; y: number; typ: string; utlost?: boolean };

// Hog är guld eller en död vandrares packning på golvet (hog i strid.go).
export type Hog = { x: number; y: number; guld: number; facklor: number; dod?: number; kista?: boolean; foremal?: { id: number; typ: string }[] };

export type Vandrarvy = {
  nr: number;
  klass: string;
  liv: number;
  maxLiv: number;
  dod?: boolean;
  dogTakt?: number;
  slag: number;
  traffad?: number;
  x: number;
  y: number;
  franX: number;
  franY: number;
  steg: number;
  tid?: number; // hur många takter steget tar, om det inte är som vanligt
  bar?: string[]; // det vandraren har på sig (dockan)
  slocknad?: boolean; // facklan brinner inte
  uppe?: boolean;
  ingang: [number, number];
};

// Nal är en nål man har satt på pergamentet, och Senast var och när man
// senast såg den andra (pergamentet.go).
export type Nal = { x: number; y: number; typ: string };

export type Kartlage = {
  chunkSida: number;
  minne: Minne; // det man ser och har sett
  borta: Set<string>; // "x,y" för facklorna som har tagits
  fackla: number; // hur mycket som är kvar av den egna facklan, 0–1
  varelser: Varelsevy[];
  hogar: Hog[];
  fallor: Fallvy[];
  radie: number; // hur långt den egna facklan lyser
  vandrare: Vandrarvy[];
  namn: Map<number, string>;
  du: number;
  takt: number;
  taktMs: number;
  takterPerSteg: number;
  pausad: boolean;
  nalar?: Nal[];
  uppsatta?: Uppsattvy[];
  hem?: [number, number]; // den närmaste väg upp man känner till, dit pilen hem pekar
  ner?: [number, number]; // den närmaste trappan ner, för den som har kompassen (docs/botten.md)
  sovaren?: [number, number]; // det som sover, när man hör det efter att djupet har vaknat (docs/hjartstenen.md)
  natt?: Nattvy; // natten, med bågen runt minikartan och ljusschaktet
  nivaBand?: number; // hur många chunkrader isär nivåerna ligger (nivaer.go)
  niva?: number; // nivån den egna vandraren är på, 1 överst
  sedd?: number; // hur många procent av nivån man har sett (docs/storleken.md)
  vagnar?: Vagnvy[]; // gruvbanans vagnar nära (banan.go)
  djur?: Djurvy[]; // djuren man ser (djuren.go)
  bruk?: Brukvy[]; // det utlagda, elden och betena (bruket.go)
  framlingar?: Framlingvy[]; // främlingarna man ser (framlingar.go)
};

// Vagnvy är en av gruvbanans vagnar (vagnvy i banan.go): rutan den står
// på, om den står vid ändstationen, och vridningen längs rälsen.
export type Vagnvy = { x: number; y: number; nere?: boolean; v?: number };

// Rutornas färger (rutorna i djupet.go). En gömd port kommer som vägg.
const farger: Record<string, string> = {
  ".": "#3a3446",
  "<": "#3a3446",
  ">": "#120d10",
  "%": "#6b4a2e",
  "=": "#3e6f9e",
  "~": "#2f6e86",
  w: "#173a52",
  _: "#050407",
};
const vaggFarg = "#0d0b11";
const vaggKant = "#1f1a27";

// kameransTid är tidskonstanten för kamerans efterglidning, i ms.
const kameransTid = 160;
// synligt är ungefär så många rutor som syns tvärs över den kortaste sidan.
const synligt = 13;

// Kartvy är det spelarsidan behöver av en karta, platt eller snett
// ovanifrån.
export interface Kartvy {
  nyaChunks(chunks: Chunkvy[]): void;
  rutaPa(klientX: number, klientY: number): [number, number] | null; // rutan under en punkt i fönstret
  glom(): void;
  uppdatera(lage: Kartlage): void;
  stanna(): void;
}

export class PlattKarta implements Kartvy {
  private ctx: CanvasRenderingContext2D;
  private lage: Kartlage | null = null;
  private chunks = new Map<string, string>(); // "cx,cy" → rutorna
  private mottagen = 0; // när lage kom, för att räkna takten mellan tillstånden
  private kamera: { x: number; y: number } | null = null;
  private forraBild = 0;
  private storlek = 32; // en rutas sida i punkter
  private igang = false;

  constructor(
    private canvas: HTMLCanvasElement,
    private vidTryck: (x: number, y: number) => void,
  ) {
    this.ctx = canvas.getContext("2d")!;
    canvas.addEventListener("pointerdown", (e) => {
      const r = canvas.getBoundingClientRect();
      const ruta = this.rutaVid(e.clientX - r.left, e.clientY - r.top);
      if (ruta) this.vidTryck(ruta[0], ruta[1]);
    });
  }

  rutaPa(klientX: number, klientY: number): [number, number] | null {
    const r = this.canvas.getBoundingClientRect();
    if (klientX < r.left || klientY < r.top || klientX > r.right || klientY > r.bottom) return null;
    return this.rutaVid(klientX - r.left, klientY - r.top);
  }

  // nyaChunks lägger till chunkar som kvällen har skickat.
  nyaChunks(chunks: Chunkvy[]) {
    for (const c of chunks) this.chunks.set(c.cx + "," + c.cy, c.rutor);
  }

  // glom glömmer djupet, när en ny vandring börjar eller sidan ansluter
  // igen och får chunkarna på nytt.
  glom() {
    this.chunks.clear();
  }

  // ruta ger rutan på läget, eller "" när sidan inte har chunken.
  private ruta(x: number, y: number): string {
    const n = this.lage!.chunkSida;
    const cx = Math.floor(x / n);
    const cy = Math.floor(y / n);
    const c = this.chunks.get(cx + "," + cy);
    if (!c) return "";
    return c[(y - cy * n) * n + (x - cx * n)];
  }

  // uppdatera tar emot ett nytt tillstånd.
  uppdatera(lage: Kartlage) {
    this.lage = lage;
    this.mottagen = performance.now();
    if (!this.igang) {
      this.igang = true;
      this.kamera = null;
      requestAnimationFrame((t) => this.bild(t));
    }
  }

  // stanna slutar rita, när sidan lämnar vandringen.
  stanna() {
    this.igang = false;
    this.lage = null;
  }

  // taktNu är takten just nu med bråkdelen sedan tillståndet kom. Den går
  // högst en takt förbi den senaste, så att pricken inte glider för långt
  // när ett tillstånd dröjer, och står still under pausen.
  private taktNu(): number {
    const l = this.lage!;
    if (l.pausad) return l.takt;
    return l.takt + Math.min(1, (performance.now() - this.mottagen) / l.taktMs);
  }

  // var ger var vandraren syns just nu, mellan rutan före steget och efter.
  private var(v: Vandrarvy): [number, number] {
    const l = this.lage!;
    const p = Math.max(0, Math.min(1, (this.taktNu() - v.steg) / (v.tid || l.takterPerSteg)));
    return [v.franX + (v.x - v.franX) * p, v.franY + (v.y - v.franY) * p];
  }

  private rutaVid(px: number, py: number): [number, number] | null {
    if (!this.lage || !this.kamera) return null;
    const w = this.canvas.clientWidth;
    const h = this.canvas.clientHeight;
    const x = Math.floor((px - w / 2) / this.storlek + this.kamera.x + 0.5);
    const y = Math.floor((py - h / 2) / this.storlek + this.kamera.y + 0.5);
    const r = this.ruta(x, y);
    if (r !== "." && r !== "<" && r !== ">") return null;
    return [x, y];
  }

  private bild(tid: number) {
    if (!this.igang) return;
    requestAnimationFrame((t) => this.bild(t));
    const l = this.lage;
    if (!l) return;
    const dt = this.forraBild ? Math.min(100, tid - this.forraBild) : 0;
    this.forraBild = tid;

    // Storleken följer elementet, i skärmens upplösning.
    const dpr = window.devicePixelRatio || 1;
    const w = this.canvas.clientWidth;
    const h = this.canvas.clientHeight;
    if (this.canvas.width !== Math.round(w * dpr) || this.canvas.height !== Math.round(h * dpr)) {
      this.canvas.width = Math.round(w * dpr);
      this.canvas.height = Math.round(h * dpr);
    }
    this.storlek = Math.max(20, Math.min(56, Math.min(w, h) / synligt));
    const c = this.ctx;
    c.setTransform(dpr, 0, 0, dpr, 0, 0);

    // Kameran glider efter den egna pricken.
    const jag = l.vandrare.find((v) => v.nr === l.du && !v.uppe) ?? l.vandrare.find((v) => !v.uppe);
    if (jag) {
      const [mx, my] = this.var(jag);
      if (!this.kamera) this.kamera = { x: mx, y: my };
      const a = 1 - Math.exp(-dt / kameransTid);
      this.kamera.x += (mx - this.kamera.x) * a;
      this.kamera.y += (my - this.kamera.y) * a;
    } else if (!this.kamera) {
      return;
    }
    const k = this.kamera!;
    const r = this.storlek;
    // skarm ger rutans mitt på skärmen.
    const skarm = (x: number, y: number): [number, number] => [w / 2 + (x - k.x) * r, h / 2 + (y - k.y) * r];

    c.fillStyle = vaggFarg;
    c.fillRect(0, 0, w, h);

    // Rutorna som syns. Golvet fylls, och en vägg som gränsar till golv får
    // en ljusare kant, så att rummen syns.
    const x0 = Math.floor(k.x - w / 2 / r) - 1;
    const x1 = Math.ceil(k.x + w / 2 / r) + 1;
    const y0 = Math.floor(k.y - h / 2 / r) - 1;
    const y1 = Math.ceil(k.y + h / 2 / r) + 1;
    const golv = (t: string) => t === "." || t === "<" || t === ">" || t === "~" || t === "w" || t === "_";
    for (let y = y0; y <= y1; y++) {
      for (let x = x0; x <= x1; x++) {
        const t = this.ruta(x, y);
        if (!t || !l.minne.harSett(x, y)) continue; // det okända är svart
        const [sx, sy] = skarm(x - 0.5, y - 0.5);
        c.globalAlpha = l.minne.serNu(x, y) ? 1 : 0.35; // minnet är mörkt
        const f = farger[t];
        if (f) {
          c.fillStyle = f;
          c.fillRect(sx, sy, r + 0.5, r + 0.5);
        } else if (golv(this.ruta(x + 1, y)) || golv(this.ruta(x - 1, y)) || golv(this.ruta(x, y + 1)) || golv(this.ruta(x, y - 1))) {
          c.fillStyle = vaggKant;
          c.fillRect(sx, sy, r + 0.5, r + 0.5);
        }
        if (t === "<") {
          // Trappan upp i ägarens färg.
          const agare = l.vandrare.find((v) => v.ingang[0] === x && v.ingang[1] === y);
          c.strokeStyle = agare ? platsfarg(agare.nr) : "#f0d58e";
          c.lineWidth = 2;
          for (let s = 0; s < 3; s++) {
            const b = r * (0.36 - s * 0.1);
            c.strokeRect(sx + r / 2 - b, sy + r / 2 - b, b * 2, b * 2);
          }
        }
      }
    }
    c.globalAlpha = 1;

    // Vägarna upp man har sett, som trappan men i dagsljusets färg.
    const n = l.chunkSida;
    for (let cy = Math.floor(y0 / n); cy <= Math.floor(y1 / n); cy++) {
      for (let cx = Math.floor(x0 / n); cx <= Math.floor(x1 / n); cx++) {
        const u = l.minne.chunken(cx, cy)?.uppgang;
        if (!u) continue;
        const x = cx * n + u.x, y = cy * n + u.y;
        if (!l.minne.harSett(x, y)) continue;
        const [sx, sy] = skarm(x - 0.5, y - 0.5);
        c.strokeStyle = "#e8e4c8";
        c.lineWidth = 2;
        for (let s = 0; s < 3; s++) {
          const b = r * (0.36 - s * 0.1);
          c.strokeRect(sx + r / 2 - b, sy + r / 2 - b, b * 2, b * 2);
        }
      }
    }

    // Ljusschaktet efter dånet (natten.go).
    const schakt = l.natt?.schakt;
    if (schakt) {
      const [sx, sy] = skarm(schakt[0], schakt[1]);
      c.beginPath();
      c.arc(sx, sy, r * 0.42, 0, Math.PI * 2);
      c.fillStyle = "#fff6d8";
      c.fill();
    }

    // Fällorna man känner till, som ett kryss.
    c.strokeStyle = "#c4483a";
    c.lineWidth = 2;
    for (const f of l.fallor) {
      const [sx, sy] = skarm(f.x, f.y);
      const b = r * 0.22;
      c.globalAlpha = f.utlost ? 0.4 : 1;
      c.beginPath();
      c.moveTo(sx - b, sy - b);
      c.lineTo(sx + b, sy + b);
      c.moveTo(sx + b, sy - b);
      c.lineTo(sx - b, sy + b);
      c.stroke();
    }
    c.globalAlpha = 1;
    // Det man har lagt ut (utlagda.ts).
    ritaUtlagda(c, l.bruk, skarm, r * 0.2, "#e8e4d8");

    // Varelserna man ser, som röda prickar.
    for (const e of l.varelser) {
      if (e.liv <= 0) continue;
      const p = Math.max(0, Math.min(1, (this.taktNu() - e.steg) / e.tps));
      const [sx, sy] = skarm(e.franX + (e.x - e.franX) * p, e.franY + (e.y - e.franY) * p);
      c.beginPath();
      c.arc(sx, sy, r * 0.26, 0, Math.PI * 2);
      c.fillStyle = "#c4483a";
      c.fill();
    }

    // Djuren som små gråa prickar, och främlingarna som ljusa ringar.
    for (const d of l.djur ?? []) {
      const p = Math.max(0, Math.min(1, (this.taktNu() - d.steg) / d.tps));
      const [sx, sy] = skarm(d.franX + (d.x - d.franX) * p, d.franY + (d.y - d.franY) * p);
      c.beginPath();
      c.arc(sx, sy, r * 0.1, 0, Math.PI * 2);
      c.fillStyle = "#8a7f6e";
      c.fill();
    }
    for (const f of l.framlingar ?? []) {
      const [sx, sy] = skarm(f.x, f.y);
      c.beginPath();
      c.arc(sx, sy, r * 0.3, 0, Math.PI * 2);
      c.strokeStyle = "#e9dcc0";
      c.lineWidth = 2;
      c.stroke();
    }

    // Vandrarna, med den egna överst.
    const ordning = [...l.vandrare].filter((v) => !v.uppe && !v.dod).sort((a, b) => Number(a.nr === l.du) - Number(b.nr === l.du));
    c.textAlign = "center";
    c.textBaseline = "top";
    c.font = `${Math.max(11, Math.round(r * 0.32))}px system-ui, sans-serif`;
    for (const v of ordning) {
      if (!this.ruta(v.x, v.y)) continue; // sidan har inte djupet där
      const [vx, vy] = this.var(v);
      const [sx, sy] = skarm(vx, vy);
      c.beginPath();
      c.arc(sx, sy, r * 0.32, 0, Math.PI * 2);
      c.fillStyle = platsfarg(v.nr);
      c.fill();
      if (v.nr === l.du) {
        c.lineWidth = 3;
        c.strokeStyle = "#f0d58e";
        c.stroke();
      }
      const namn = l.namn.get(v.nr) ?? "";
      c.fillStyle = "rgba(233, 227, 214, .9)";
      c.fillText(namn, sx, sy + r * 0.42);
    }
  }
}
