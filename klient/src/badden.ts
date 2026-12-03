// Bädden: stämningen under ljuden (docs/ljudet.md), ett drön och ett brus
// utan slut per tema, med ljud som kommer då och då, ur data/ljuden.json.
// Bädden tonar över när vandraren kommer in i ett nytt tema, blir mörkare
// längre ner och sluter sig runt vandraren när facklan nästan har brunnit
// ut. Efter dånet ligger mullret kvar, i hjärtat tystnar allt utom ett
// andetag, och när djupet har vaknat slår något långt nere, fortare och
// fortare. Allt går genom stämningens grupp.
import ljudenData from "../../data/ljuden.json";
import type { Kanal } from "./grund/ljud";
import type { Ljuden } from "./ljuden";

type Bruslinga = { form: string; hz: number; q: number; styrka: number };
type Badd = {
  dron: number[];
  vag: string;
  filter: number;
  dron_styrka: number;
  brus: Bruslinga;
  puls_sek?: number;
  stunder: { ljud: string; sek: number[] }[];
};
const L = ljudenData.ljuden;
const BADDAR = L.baddar as Record<string, Badd>;

// Lage är det bädden behöver av vandringen.
export type Baddlage = {
  nere: boolean; // vandraren är nere och lever
  tema: string; // temat, eller "hjartat" i hjärtat
  niva: number;
  fackla: number; // 0–1
  danat: boolean;
  vaknat: boolean;
};

type Spelande = { namn: string; slingor: { styrka: GainNode; stopp: () => void }[]; nasta: number[] };

export class Badden {
  private kanal: Kanal | null = null;
  private nu: Spelande | null = null;
  private mullret: { styrka: GainNode; stopp: () => void } | null = null;
  private nastaPuls = 0;
  private nastaSlag = 0;
  private vaknatSedan = 0;
  private lage: Baddlage | null = null;

  constructor(private ljuden: Ljuden) {
    window.setInterval(() => this.tick(), 250);
  }

  // uppdatera tar emot vandringen som den ritas.
  uppdatera(l: Baddlage) {
    if (l.vaknat && !this.lage?.vaknat) this.vaknatSedan = performance.now();
    this.lage = l;
    const lj = this.ljuden.ljud;
    if (!lj.igang()) return;
    if (!this.kanal) {
      const g = this.ljuden.grupp("stamning");
      if (!g) return;
      this.kanal = lj.kanal(g);
    }
    const k = this.kanal!;
    const namn = l.nere && BADDAR[l.tema] ? l.tema : "";
    if (namn !== (this.nu?.namn ?? "")) this.byt(namn);
    // Djupare ner blir det mörkare, och facklan sluter ljudet runt en.
    let hz = Math.max(L.djup.min, L.djup.filter * Math.pow(L.djup.per_niva, Math.max(0, l.niva - 1)));
    if (l.fackla < L.fackla.under) {
      const del = Math.max(0, l.fackla) / L.fackla.under;
      hz = L.fackla.filter + (hz - L.fackla.filter) * del;
    }
    lj.glid(k.filter.frequency, hz, 1.5);
    // Mullret efter dånet.
    const mullra = l.nere && l.danat;
    if (mullra && !this.mullret) {
      const e = L.efter_danet;
      const b = lj.brusslinga(e.form as BiquadFilterType, e.hz, e.q, k.in);
      if (b) {
        this.mullret = b;
        lj.glid(b.styrka.gain, e.styrka, 6);
      }
    } else if (!mullra && this.mullret) {
      const m = this.mullret;
      this.mullret = null;
      lj.glid(m.styrka.gain, 0, 2);
      window.setTimeout(() => m.stopp(), 2500);
    }
  }

  // spelar ger bädden som spelar, för webbläsarprovet och för att felsöka.
  get spelar(): string {
    return this.nu?.namn ?? "";
  }

  // tyst tonar bort bädden, som när vandringen är slut.
  tyst() {
    this.lage = null;
    if (this.nu) this.byt("");
    if (this.mullret) {
      const m = this.mullret;
      this.mullret = null;
      this.ljuden.ljud.glid(m.styrka.gain, 0, 2);
      window.setTimeout(() => m.stopp(), 2500);
    }
  }

  // byt tonar bort bädden som spelar och tonar in temats.
  private byt(namn: string) {
    const lj = this.ljuden.ljud;
    const sek = L.byt_sek;
    const gammal = this.nu;
    if (gammal) {
      for (const s of gammal.slingor) lj.glid(s.styrka.gain, 0, sek);
      window.setTimeout(() => gammal.slingor.forEach((s) => s.stopp()), sek * 1000 + 500);
    }
    this.nu = null;
    const b = BADDAR[namn];
    if (!b || !this.kanal) return;
    const slingor: Spelande["slingor"] = [];
    if (b.dron.length && b.dron_styrka > 0) {
      const d = lj.tonslinga(b.dron, b.vag as OscillatorType, this.kanal.in, b.filter);
      if (d) {
        slingor.push(d);
        lj.glid(d.styrka.gain, b.dron_styrka, sek);
      }
    }
    const br = lj.brusslinga(b.brus.form as BiquadFilterType, b.brus.hz, b.brus.q, this.kanal.in);
    if (br) {
      slingor.push(br);
      lj.glid(br.styrka.gain, b.brus.styrka, sek);
    }
    const nu = performance.now();
    this.nu = { namn, slingor, nasta: b.stunder.map((s) => nu + slump(s.sek) * 1000) };
  }

  // tick spelar pulsen, stunderna och hjärtat långt nere.
  private tick() {
    const l = this.lage;
    if (!l?.nere || document.hidden || !this.ljuden.ljud.igang()) return;
    const nu = performance.now();
    const spelar = this.nu;
    const b = spelar ? BADDAR[spelar.namn] : undefined;
    if (spelar && b) {
      if (b.puls_sek && nu >= this.nastaPuls) {
        this.ljuden.spela("puls");
        this.nastaPuls = nu + b.puls_sek * 1000;
      }
      b.stunder.forEach((s, i) => {
        if (nu < spelar.nasta[i]) return;
        this.ljuden.spela(s.ljud);
        spelar.nasta[i] = nu + slump(s.sek) * 1000;
      });
    }
    // När djupet har vaknat slår något långt nere, fortare och fortare.
    if (l.vaknat && nu >= this.nastaSlag) {
      const [fran, till] = L.vaknat.sek;
      const del = Math.min(1, (nu - this.vaknatSedan) / 120000);
      this.ljuden.spela(L.vaknat.ljud);
      this.nastaSlag = nu + (fran + (till - fran) * del) * 1000;
    }
  }
}

const slump = (s: number[]) => s[0] + Math.random() * (s[1] - s[0]);
