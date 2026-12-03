// Ljuden, gjorda i kod med grundens Web Audio efter recepten i
// data/ljuden.json (docs/ljudet.md): ljuden genom väggarna (docs/sparen.md),
// händelsernas (docs/rummen.md), djupets och stämningens. Ljuden genom
// väggarna hörs svagare ju längre bort, och från vänster eller höger efter
// var de är på skärmen. Webbläsaren tillåter ljud först när man har tryckt
// på något, så ljudet startar vid första trycket.
//
// Varje sorts ljud går genom sin grupp, med sitt reglage i pausmenyn
// (installningar.ts, docs/ljudet.md): musiken, stämningen, ljuden och
// gränssnittet. Under pausen tystnar ljuden, och stämningen och musiken
// spelar lågt.
import ljudenData from "../../data/ljuden.json";
import { Ljud } from "./grund/ljud";
import { installningar, LJUDGRUPPER, vidAndring, type Ljudgrupp } from "./installningar";

// Ljuddel och Ljudrecept är ett ljud ur data/ljuden.json (ljuden.go).
type Ljuddel = {
  typ: string;
  form?: string;
  hz: number;
  hz_slump?: number;
  till?: number;
  till_del?: number;
  vid?: number;
  vid_slump?: number;
  langd?: number;
  styrka: number;
  filter?: number;
  ggr?: number;
  mellan?: number;
  hz_steg?: number;
  styrka_steg?: number;
  skalas?: boolean;
};
type Ljudrecept = { grupp: string; styrka?: number; pan_slump?: number; delar: Ljuddel[] };
const RECEPT = ljudenData.ljuden.ljud as Record<string, Ljudrecept>;

// ljudnamn ger namnen på ljuden i gruppen, för sidan med ljuden.
export function ljudnamn(grupp: Ljudgrupp): string[] {
  return Object.keys(RECEPT).filter((n) => RECEPT[n].grupp === grupp);
}

// Ljudval är hur ett ljud spelas: från vilket håll (-1 vänster, 1 höger),
// hur starkt (0–1, gånger receptets) och hur många gånger längre de delar
// som skalas varar.
export type Ljudval = { pan?: number; styrka?: number; skala?: number };

// Ljudvy är ett ljud vandraren hör (ljudvy i sparen.go).
export type Ljudvy = { sort: string; takt: number; styrka: number; dx: number; dy: number };

// Hur starkt varje grupp spelar under pausen.
const UNDER_PAUSEN: Record<Ljudgrupp, number> = { musik: 0.5, stamning: 0.35, ljuden: 0, granssnitt: 1 };

export class Ljuden {
  readonly ljud = new Ljud();
  private senast = -1; // takten för det senaste ljudet som har spelats
  private spelade = new Set<string>(); // ljuden i den takten, så att två i samma takt båda hörs
  private grupper: Partial<Record<Ljudgrupp, GainNode>> = {};
  private pausad = false;
  readonly spelat: string[] = []; // de senaste ljuden, nyast sist

  constructor() {
    const starta = () => this.ljud.start();
    window.addEventListener("pointerdown", starta);
    window.addEventListener("keydown", starta);
    this.ljud.nar(() => {
      for (const g of LJUDGRUPPER) {
        const n = this.ljud.grupp(this.styrka(g));
        if (n) this.grupper[g] = n;
      }
    });
    vidAndring(() => this.stall(0.15));
  }

  // grupp ger vägen för en sorts ljud.
  grupp(g: Ljudgrupp): AudioNode | undefined {
    return this.grupper[g];
  }

  private styrka(g: Ljudgrupp): number {
    return installningar[g] * (this.pausad ? UNDER_PAUSEN[g] : 1);
  }

  // stall ställer grupperna efter inställningarna och pausen.
  private stall(sek: number) {
    for (const g of LJUDGRUPPER) {
      const n = this.grupper[g];
      if (n) this.ljud.glid(n.gain, this.styrka(g), sek);
    }
  }

  // pausa tystnar ljuden under pausen, och låter dem komma tillbaka.
  pausa(ja: boolean) {
    if (this.pausad === ja) return;
    this.pausad = ja;
    this.stall(0.6);
  }

  // prov spelar ett ljud ur gruppen, när man har ställt dess reglage i
  // pausmenyn, så att man hör vad reglaget gäller.
  prov(g: Ljudgrupp | "allt") {
    this.spela(g === "allt" ? "prov_granssnitt" : "prov_" + g);
  }

  // spela spelar ljudet med namnet ur data/ljuden.json, genom sin grupp.
  spela(namn: string, val: Ljudval = {}) {
    const lj = this.ljud;
    const r = RECEPT[namn];
    if (!r) return;
    // De senaste ljuden, för webbläsarprovet och för att felsöka.
    this.spelat.push(namn);
    if (this.spelat.length > 40) this.spelat.shift();
    if (!lj.igang()) return;
    const pan = val.pan ?? (r.pan_slump ? (Math.random() * 2 - 1) * r.pan_slump : 0);
    const skala = val.skala ?? 1;
    let slut = 0;
    for (const d of r.delar) {
      const ggr = Math.max(1, d.ggr ?? 1);
      slut = Math.max(slut, (d.vid ?? 0) + (ggr - 1) * (d.mellan ?? 0) + (d.langd ?? 0) * (d.skalas ? skala : 1) + (d.typ === "klocka" ? 5 : 0));
    }
    const till = lj.riktning(pan, (r.styrka ?? 1) * (val.styrka ?? 1), this.grupper[r.grupp as Ljudgrupp], slut + 1);
    const nu = lj.nu() + 0.02;
    for (const d of r.delar) {
      const ggr = Math.max(1, d.ggr ?? 1);
      for (let i = 0; i < ggr; i++) {
        const nar = nu + (d.vid ?? 0) + i * (d.mellan ?? 0) + Math.random() * (d.vid_slump ?? 0);
        const hz = d.hz + i * (d.hz_steg ?? 0) + Math.random() * (d.hz_slump ?? 0);
        const styrka = d.styrka + i * (d.styrka_steg ?? 0);
        const langd = (d.langd ?? 0) * (d.skalas ? skala : 1);
        if (d.typ === "brus") lj.brus(d.form as BiquadFilterType, hz, nar, langd, styrka, till);
        else if (d.typ === "ton") lj.glidton(d.form as OscillatorType, hz, d.till ?? hz * (d.till_del ?? 1), nar, langd, styrka, d.filter ?? 2000, till);
        else if (d.typ === "klocka") lj.klocka(hz, nar, styrka, till);
      }
    }
  }

  // glimt spelar ljudet till en glimt i trappans topp (lobbyglimtar.ts),
  // med styrkan 0–1. Mullret varar några sekunder.
  glimt(sort: string, styrka: number) {
    if (sort === "mullra") this.spela("mullra", { skala: 4 });
    else this.spela(sort, { pan: Math.random() - 0.5, styrka: 0.25 + 0.75 * styrka });
  }

  // glom glömmer vilka ljud som har spelats, när en ny vandring börjar.
  glom() {
    this.senast = -1;
    this.spelade.clear();
  }

  // nya spelar ljuden genom väggarna som har kommit sedan förra gången. De
  // som redan fanns när sidan kom in spelas inte.
  nya(ljud: Ljudvy[]) {
    if (this.senast < 0) {
      this.senast = Math.max(0, ...ljud.map((l) => l.takt));
      for (const l of ljud) if (l.takt === this.senast) this.spelade.add(nyckel(l));
      return;
    }
    for (const l of ljud) {
      if (l.takt < this.senast || this.spelade.has(nyckel(l))) continue;
      if (l.takt > this.senast) {
        this.senast = l.takt;
        this.spelade.clear();
      }
      this.spelade.add(nyckel(l));
      // Kartan ses snett: öster är åt höger och söder åt vänster.
      const a = Math.abs(l.dx) + Math.abs(l.dy) || 1;
      this.spela(l.sort, { pan: ((l.dx - l.dy) / a) * 0.8, styrka: 0.25 + 0.75 * l.styrka });
    }
  }
}

const nyckel = (l: Ljudvy) => `${l.takt}:${l.sort}:${l.dx},${l.dy}`;
