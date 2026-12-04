// Musiken, gjord i kod efter data/musiken.json (docs/ljudet.md). Visan
// spelas på trappans topp i lobbyn och tystnar när vandraren går ner. I
// djupet är musiken sparsam: visan hörs ibland långt bort, mörkare ju
// längre ner, den handelsresande nynnar när man är nära henom, en puls och
// en trumma kommer när något jagar, och de stora korten har en kort fras.
// Allt går genom musikens grupp.
import musikenData from "../../data/musiken.json";
import { type Instrument, type Kanal, Spelare, type Stycke } from "./grund/ljud";
import type { Ljuden } from "./ljuden";
import type { Kortvy } from "./spelkort";
import type { Framlingvy, Varelsevy } from "./platt";

const M = musikenData.musiken;
const INSTRUMENT = M.instrument as Record<string, Instrument>;
const ACKORD = M.ackord as Record<string, string[]>;
const FRASER = M.fraser as Record<string, Stycke>;
const KORT = M.kort as Record<string, string>;

// Musiklage är det musiken behöver av vandringen, varje gång den ritas.
export type Musiklage = {
  nere: boolean; // vandraren är nere och lever
  niva: number;
  x: number;
  y: number;
  varelser: Varelsevy[];
  framlingar: Framlingvy[];
  vaknat?: boolean; // djupet har vaknat, och det som sov i hjärtat är efter en
};

export class Musiken {
  private lobbyn: { kanal: Kanal; spelare: Spelare } | null = null;
  private handlaren: { kanal: Kanal; spelare: Spelare } | null = null;
  private lage: Musiklage | null = null;
  private djupast = 0; // den djupaste nivån under vandringen
  private nastaVisa = 0; // när visan hörs i djupet nästa gång
  private jakt = 0; // jaktens styrka, 0–1
  private nastaSlag = 0;
  private slagNr = 0;
  private pausad = false;
  private villLobbyn = false;
  private senast = performance.now();

  constructor(private ljuden: Ljuden) {
    window.setInterval(() => this.tick(), 50);
  }

  // kanal ger en ny kanal genom musikens grupp.
  private kanal(): Kanal | null {
    const g = this.ljuden.grupp("musik");
    return g ? this.ljuden.ljud.kanal(g) : null;
  }

  // iLobbyn spelar visan medan lobbyn syns, och låter den klinga ut när
  // vandraren går ner.
  iLobbyn(ja: boolean) {
    const lj = this.ljuden.ljud;
    this.villLobbyn = ja;
    if (ja && !this.lobbyn && lj.igang()) {
      const kanal = this.kanal();
      if (!kanal) return;
      const spelare = new Spelare(lj, M.visan as Stycke, INSTRUMENT, ACKORD, kanal);
      spelare.starta();
      this.lobbyn = { kanal, spelare };
    } else if (!ja && this.lobbyn) {
      const l = this.lobbyn;
      this.lobbyn = null;
      l.spelare.stoppa(1);
      lj.glid(l.kanal.styrka.gain, 0, 3);
    }
  }

  // glom glömmer vandringen, när en ny börjar.
  glom() {
    this.djupast = 0;
    this.nastaVisa = performance.now() + M.djupet.mellan_sek[0] * 500;
  }

  // pausa tystar jakten under pausen; visan och fraserna får klinga.
  pausa(ja: boolean) {
    this.pausad = ja;
  }

  // uppdatera tar emot vandringen som den ritas.
  uppdatera(l: Musiklage | null) {
    this.lage = l;
    if (!l?.nere) {
      this.sluta(this.handlaren);
      this.handlaren = null;
      return;
    }
    if (this.djupast > 0 && l.niva > this.djupast) this.fras("ny_niva");
    this.djupast = Math.max(this.djupast, l.niva);
    if (!this.nastaVisa) this.glom();
    // Den handelsresande nynnar, starkare ju närmare man är.
    let narmast = Infinity;
    for (const f of l.framlingar) {
      if (f.sort === "handlare") narmast = Math.min(narmast, Math.hypot(f.x - l.x, f.y - l.y));
    }
    const lj = this.ljuden.ljud;
    if (narmast <= M.handlaren_rutor) {
      if (!this.handlaren && lj.igang()) {
        const kanal = this.kanal();
        if (kanal) {
          kanal.styrka.gain.value = 0;
          const spelare = new Spelare(lj, M.handlaren as Stycke, INSTRUMENT, ACKORD, kanal);
          spelare.starta();
          this.handlaren = { kanal, spelare };
        }
      }
      if (this.handlaren) lj.glid(this.handlaren.kanal.styrka.gain, 1 - narmast / (M.handlaren_rutor + 1), 0.8);
    } else if (this.handlaren) {
      this.sluta(this.handlaren);
      this.handlaren = null;
    }
  }

  // kort spelar frasen för ett stort kort som vänds upp, som döden eller
  // gryningen.
  kort(nya: Kortvy[]) {
    const k = nya.find((k) => k.stor && KORT[k.bild]);
    if (k) this.fras(KORT[k.bild]);
  }

  // fras spelar en av de korta fraserna en gång.
  fras(namn: string, kanal: Kanal | null = this.kanal()): number {
    const s = FRASER[namn];
    if (!s || !kanal || !this.ljuden.ljud.igang()) return 0;
    const sek = new Spelare(this.ljuden.ljud, s, INSTRUMENT, ACKORD, kanal).enFras();
    window.setTimeout(() => kanal.in.disconnect(), (sek + 4) * 1000);
    return sek;
  }

  // visan spelar en fras ur visan långt bort, mörkare ju längre ner.
  visan(niva: number) {
    const kanal = this.kanal();
    if (!kanal || !this.ljuden.ljud.igang()) return;
    const d = M.djupet;
    kanal.filter.frequency.value = d.filter * Math.pow(d.per_niva_filter, Math.max(0, niva - 1));
    kanal.styrka.gain.value = d.styrka;
    kanal.pan.pan.value = Math.random() * 1.2 - 0.6;
    const sek = new Spelare(this.ljuden.ljud, M.visan as Stycke, INSTRUMENT, ACKORD, kanal).enFras();
    window.setTimeout(() => kanal.in.disconnect(), (sek + 4) * 1000);
  }

  // jakten ger jaktens styrka just nu, för webbläsarprovet och för att
  // felsöka.
  get jaktStyrka(): number {
    return this.jakt;
  }

  // spelar säger vad som spelar, för webbläsarprovet och för att felsöka.
  get spelar(): string[] {
    const ut: string[] = [];
    if (this.lobbyn) ut.push("visan");
    if (this.handlaren) ut.push("handlaren");
    if (this.jakt > 0.01) ut.push("jakten");
    return ut;
  }

  private sluta(s: { kanal: Kanal; spelare: Spelare } | null) {
    if (!s) return;
    s.spelare.stoppa(1);
    this.ljuden.ljud.glid(s.kanal.styrka.gain, 0, 2);
  }

  // tick spelar jakten och visan i djupet.
  private tick() {
    const nu = performance.now();
    const dt = (nu - this.senast) / 1000;
    this.senast = nu;
    const l = this.lage;
    // När djupet har vaknat är det som sov i hjärtat alltid efter en, och
    // jakten är långsammare och tyngre (docs/hjartstenen.md).
    const vaknat = !!l?.nere && !!l.vaknat;
    const jagas = !!l?.nere && !this.pausad && (vaknat || l.varelser.some((v) => v.jagar));
    const j = vaknat ? M.jakten_hjartat : M.jakten;
    this.jakt = jagas ? Math.min(1, this.jakt + dt / j.in_sek) : Math.max(0, this.jakt - dt / j.ut_sek);
    if (document.hidden || !this.ljuden.ljud.igang()) return;
    // Webbläsaren tillåter ljud först efter ett tryck, så visan i lobbyn
    // börjar när ljudet har startat.
    if (this.villLobbyn && !this.lobbyn) this.iLobbyn(true);
    if (this.jakt > 0.01 && nu >= this.nastaSlag) {
      // Pulsen på varje slag, trumman på det första och tredje.
      if (this.slagNr % 2 === 0) this.ljuden.spela(j.trumma, { styrka: this.jakt });
      this.ljuden.spela(j.puls, { styrka: this.jakt });
      this.slagNr++;
      this.nastaSlag = nu + (60 / j.tempo) * 1000;
    } else if (this.jakt <= 0.01) this.slagNr = 0;
    // Visan långt bort, när inget annat spelar.
    if (l?.nere && !this.pausad && this.nastaVisa && nu >= this.nastaVisa) {
      if (this.jakt < 0.01 && !this.handlaren) this.visan(l.niva);
      const d = M.djupet;
      const sek = Math.max(d.mellan_sek[1], d.mellan_sek[0] - d.per_niva * (l.niva - 1));
      this.nastaVisa = nu + sek * (0.7 + Math.random() * 0.6) * 1000;
    }
  }
}
