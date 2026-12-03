// Ljuden genom väggarna (docs/sparen.md), gjorda i kod med grundens Web
// Audio: strid, ett skrik, en fälla, en klocka och ett rop som tystnar, och
// händelsernas ljud (docs/rummen.md).
// De hörs svagare ju längre bort, och från vänster eller höger efter var de
// är på skärmen. Webbläsaren tillåter ljud först när man har tryckt på
// något, så ljudet startar vid första trycket.
//
// Varje sorts ljud går genom sin grupp, med sitt reglage i pausmenyn
// (installningar.ts, docs/ljudet.md): musiken, stämningen, ljuden och
// gränssnittet. Under pausen tystnar ljuden, och stämningen och musiken
// spelar lågt.
import { Ljud } from "./grund/ljud";
import { installningar, LJUDGRUPPER, vidAndring, type Ljudgrupp } from "./installningar";

// Ljudvy är ett ljud vandraren hör (ljudvy i sparen.go).
export type Ljudvy = { sort: string; takt: number; styrka: number; dx: number; dy: number };

// Hur starkt varje grupp spelar under pausen.
const UNDER_PAUSEN: Record<Ljudgrupp, number> = { musik: 0.5, stamning: 0.35, ljuden: 0, granssnitt: 1 };

export class Ljuden {
  readonly ljud = new Ljud();
  private senast = -1; // takten för det senaste ljudet som har spelats
  private grupper: Partial<Record<Ljudgrupp, GainNode>> = {};
  private pausad = false;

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
    const lj = this.ljud;
    if (!lj.igang()) return;
    const nu = lj.nu() + 0.02;
    const till = (grupp: Ljudgrupp) => lj.riktning(0, 1, this.grupper[grupp]);
    switch (g) {
      case "musik":
        lj.klocka(392, nu, 0.6, till("musik"));
        break;
      case "stamning":
        lj.brus("bandpass", 420, nu, 1.6, 0.5, till("stamning"));
        break;
      case "ljuden":
      case "allt":
        lj.brus("highpass", 2200, nu, 0.08, 0.6, till(g === "allt" ? "granssnitt" : "ljuden"));
        lj.glidton("triangle", 180, 70, nu + 0.02, 0.15, 0.6, 900, till(g === "allt" ? "granssnitt" : "ljuden"));
        break;
      case "granssnitt":
        lj.brus("bandpass", 3000, nu, 0.12, 0.5, till("granssnitt"));
        break;
    }
  }

  // glom glömmer vilka ljud som har spelats, när en ny vandring börjar.
  // vind spelar ett svagt drag uppifrån, som växer och dör bort.
  vind() {
    const lj = this.ljud;
    if (!lj.igang()) return;
    const nu = lj.nu() + 0.05;
    lj.brus("bandpass", 380 + Math.random() * 200, nu, 3.5, 0.18, lj.riktning(Math.random() * 1.2 - 0.6, 0.6, this.grupper.stamning));
  }

  // droppe spelar en droppe som faller i vatten, någonstans i mörkret.
  droppe() {
    const lj = this.ljud;
    if (!lj.igang()) return;
    const nu = lj.nu() + 0.02;
    const till = lj.riktning(Math.random() * 1.6 - 0.8, 0.35, this.grupper.stamning);
    const hz = 900 + Math.random() * 700;
    lj.glidton("sine", hz, hz * 0.55, nu, 0.12, 0.25, 3000, till);
  }

  // mullra spelar ett lågt mullrande långt nere, som växer och dör bort,
  // när vandringen börjar (docs/stamningen.md).
  mullra(sek: number) {
    const lj = this.ljud;
    if (!lj.igang()) return;
    const nu = lj.nu() + 0.05;
    const till = lj.riktning(0, 1, this.grupper.stamning, sek + 1);
    lj.brus("lowpass", 85, nu, sek, 0.55, till);
    lj.glidton("sine", 46, 31, nu + 0.2, sek * 0.9, 0.4, 220, till);
  }

  // glimt spelar ljudet till en glimt i trappans topp (lobbyglimtar.ts):
  // ett av ljuden genom väggarna, eller mullret, med styrkan 0–1.
  glimt(sort: string, styrka: number) {
    if (sort === "mullra") this.mullra(4);
    else this.spela({ sort, takt: 0, styrka, dx: Math.random() - 0.5, dy: -1 });
  }

  glom() {
    this.senast = -1;
  }

  // nya spelar ljuden som har kommit sedan förra gången. De som redan
  // fanns när sidan kom in spelas inte.
  nya(ljud: Ljudvy[]) {
    if (this.senast < 0) {
      this.senast = Math.max(0, ...ljud.map((l) => l.takt));
      return;
    }
    for (const l of ljud) {
      if (l.takt <= this.senast) continue;
      this.senast = l.takt;
      this.spela(l);
    }
  }

  private spela(l: Ljudvy) {
    const lj = this.ljud;
    if (!lj.igang()) return;
    // Kartan ses snett: öster är åt höger och söder åt vänster.
    const a = Math.abs(l.dx) + Math.abs(l.dy) || 1;
    const till = lj.riktning(((l.dx - l.dy) / a) * 0.8, 0.25 + 0.75 * l.styrka, this.grupper.stamning);
    const nu = lj.nu() + 0.02;
    switch (l.sort) {
      case "strid":
        for (let i = 0; i < 3; i++) {
          lj.brus("highpass", 2200, nu + i * 0.22, 0.08, 0.5, till);
          lj.glidton("triangle", 180, 70, nu + i * 0.22 + 0.02, 0.15, 0.5, 900, till);
        }
        break;
      case "skrik":
        lj.glidton("sawtooth", 760, 320, nu, 0.6, 0.35, 1600, till);
        break;
      case "falla":
        lj.brus("lowpass", 420, nu, 0.7, 0.8, till);
        lj.glidton("square", 120, 50, nu, 0.3, 0.4, 600, till);
        break;
      case "klocka":
        lj.klocka(196, nu, 0.9, till);
        lj.klocka(196, nu + 1.4, 0.7, till);
        break;
      case "dor":
        lj.glidton("sine", 330, 90, nu, 1.3, 0.45, 1200, till);
        break;
      // Händelserna (handelser.go, docs/rummen.md).
      case "damm":
        lj.brus("bandpass", 1800, nu, 1.6, 0.25, till);
        lj.glidton("triangle", 90, 60, nu + 0.3, 0.5, 0.25, 400, till);
        break;
      case "eko":
        for (let i = 0; i < 4; i++) lj.brus("lowpass", 300, nu + i * 0.55, 0.08, 0.45 - i * 0.08, till);
        break;
      case "knak":
        lj.glidton("sawtooth", 140, 90, nu, 0.35, 0.3, 500, till);
        lj.glidton("sawtooth", 120, 70, nu + 0.45, 0.4, 0.25, 500, till);
        break;
      case "vagn":
        for (let i = 0; i < 8; i++) lj.brus("lowpass", 520, nu + i * 0.18, 0.06, 0.25 + i * 0.03, till);
        lj.glidton("square", 80, 50, nu + 1.5, 0.3, 0.3, 300, till);
        break;
      case "droppe":
        for (let i = 0; i < 3; i++) lj.glidton("sine", 1300, 700, nu + i * 0.6, 0.12, 0.25, 3000, till);
        break;
      case "klang":
        lj.klocka(1318, nu, 0.25, till);
        lj.klocka(1760, nu + 0.25, 0.2, till);
        lj.klocka(1568, nu + 0.6, 0.18, till);
        break;
      case "puff":
        lj.brus("highpass", 900, nu, 0.5, 0.35, till);
        break;
      case "vag":
        lj.brus("bandpass", 420, nu, 2.5, 0.2, till);
        break;
      // En kedja som rasslar genom väggen, som fångens.
      case "kedja":
        for (let i = 0; i < 6; i++) lj.brus("bandpass", 2600 - i * 120, nu + i * 0.09, 0.05, 0.3, till);
        lj.glidton("square", 140, 90, nu + 0.6, 0.15, 0.2, 700, till);
        break;
      case "ras":
        lj.brus("lowpass", 600, nu, 1.1, 0.6, till);
        lj.glidton("square", 110, 45, nu, 0.5, 0.35, 500, till);
        break;
      // Djupet lever (lever.go, docs/djupet-lever.md): varelserna man hör
      // genom väggarna, djuren som flyr och främlingarna.
      case "krafs":
        for (let i = 0; i < 5; i++) lj.brus("highpass", 3000 + Math.random() * 1500, nu + i * 0.07 + Math.random() * 0.03, 0.03, 0.22, till);
        break;
      case "vas":
        lj.brus("highpass", 4200, nu, 0.9, 0.3, till);
        break;
      case "tunga_steg":
        for (let i = 0; i < 3; i++) {
          lj.brus("lowpass", 160, nu + i * 0.6, 0.12, 0.6, till);
          lj.glidton("sine", 70, 45, nu + i * 0.6, 0.18, 0.45, 300, till);
        }
        break;
      case "viskning":
        for (let i = 0; i < 3; i++) lj.brus("bandpass", 2400 + Math.random() * 800, nu + i * 0.35, 0.25, 0.18, till);
        break;
      case "skrammel":
        for (let i = 0; i < 6; i++) lj.glidton("triangle", 700 + Math.random() * 500, 400, nu + i * 0.06 + Math.random() * 0.04, 0.05, 0.3, 2500, till);
        break;
      case "andas":
        lj.brus("lowpass", 220, nu, 2.2, 0.5, till);
        lj.brus("lowpass", 180, nu + 2.6, 2.8, 0.45, till);
        break;
      case "gnag":
        for (let i = 0; i < 8; i++) lj.brus("bandpass", 1500, nu + i * 0.11, 0.05, 0.2, till);
        break;
      case "klirr":
        lj.klocka(2093, nu, 0.15, till);
        lj.klocka(2637, nu + 0.12, 0.12, till);
        lj.klocka(2349, nu + 0.3, 0.1, till);
        break;
      case "host":
        lj.brus("bandpass", 700, nu, 0.18, 0.4, till);
        lj.brus("bandpass", 650, nu + 0.35, 0.22, 0.35, till);
        break;
      case "flax":
        for (let i = 0; i < 10; i++) lj.brus("bandpass", 900, nu + i * 0.06, 0.04, 0.25, till);
        lj.glidton("sine", 5200, 4600, nu + 0.1, 0.05, 0.08, 9000, till);
        break;
      case "pip":
        for (let i = 0; i < 3; i++) lj.glidton("sine", 3800, 4400, nu + i * 0.14, 0.06, 0.12, 9000, till);
        break;
      case "plask":
        lj.brus("bandpass", 1200, nu, 0.3, 0.35, till);
        lj.glidton("sine", 900, 400, nu + 0.02, 0.15, 0.2, 2500, till);
        break;
      case "skrap":
        lj.brus("bandpass", 2800, nu, 0.6, 0.18, till);
        lj.brus("bandpass", 2600, nu + 0.8, 0.5, 0.15, till);
        break;
    }
  }
}
