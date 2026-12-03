// Ljudet i Web Audio, utan ljudfiler. Det här är ramen: ljudkontexten,
// huvudvolymen, avstängningen, toner, brus, kanaler med filter och
// panorering, och en spelare för melodier skrivna som noter. Vad som
// spelas och när bestämmer spelet.

// Instrument är en ton: vågform, attack och släpp i sekunder, lågpassfilter
// i Hz, vibrato i Hz (0 för inget) och styrka.
export type Instrument = {
  vag: OscillatorType;
  attack: number;
  slapp: number;
  filter: number;
  vibrato: number;
  styrka: number;
};

// Kanal är en väg till högtalarna med egen styrka, lågpassfilter och
// panorering, som musik från ett annat rum kan skickas genom.
export type Kanal = {
  in: GainNode;
  styrka: GainNode;
  filter: BiquadFilterNode;
  pan: StereoPannerNode;
};

const lagringsnyckel = "ljud";

type Installning = { pa: boolean; volym: number };

function lasInstallning(): Installning {
  try {
    const s = JSON.parse(localStorage.getItem(lagringsnyckel) ?? "");
    if (typeof s.pa === "boolean" && typeof s.volym === "number") return s;
  } catch {
    // inget sparat
  }
  return { pa: true, volym: 0.5 };
}

const NOTER: Record<string, number> = { C: -9, D: -7, E: -5, F: -4, G: -2, A: 0, B: 2 };

// frekvens ger tonen i Hz för ett tonnamn som F#5 eller Bb3.
export function frekvens(namn: string): number {
  const m = /^([A-G])(#|b)?([0-8])$/.exec(namn);
  if (!m) return 0;
  const halvtoner = NOTER[m[1]] + (m[2] === "#" ? 1 : m[2] === "b" ? -1 : 0) + (Number(m[3]) - 4) * 12;
  return 440 * Math.pow(2, halvtoner / 12);
}

// Ton är en ton i en fras: tonnamnet (eller "-" för paus), när den börjar
// och hur länge den varar, i slag.
export type Ton = { namn: string; start: number; langd: number };

// lasTakter läser en rad som "F#5:2 A5:1 | A5:3" till toner, och säger hur
// många slag det blev.
export function lasTakter(rad: string): { toner: Ton[]; slag: number } {
  const toner: Ton[] = [];
  let slag = 0;
  for (const del of rad.split(/\s+/)) {
    if (!del || del === "|") continue;
    const [namn, l] = del.split(":");
    const langd = Number(l);
    if (!(langd > 0)) continue;
    if (namn !== "-") toner.push({ namn, start: slag, langd });
    slag += langd;
  }
  return { toner, slag };
}

export class Ljud {
  private ctx: AudioContext | null = null;
  private huvud: GainNode | null = null;
  private brusbuffer: AudioBuffer | null = null;
  private inst = lasInstallning();
  private lyssnare: (() => void)[] = [];

  // start skapar ljudkontexten. Webbläsaren tillåter ljud först när man
  // har tryckt på något, så start anropas från ett klick.
  start(): void {
    if (this.ctx) {
      if (this.ctx.state === "suspended") void this.ctx.resume();
      return;
    }
    const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return;
    this.ctx = new AC();
    this.huvud = this.ctx.createGain();
    this.huvud.gain.value = this.malvolym();
    this.huvud.connect(this.ctx.destination);
    // Två sekunder brus att filtrera till vind, sorl och prassel.
    const n = this.ctx.sampleRate * 2;
    this.brusbuffer = this.ctx.createBuffer(1, n, this.ctx.sampleRate);
    const d = this.brusbuffer.getChannelData(0);
    for (let i = 0; i < n; i++) d[i] = Math.random() * 2 - 1;
    for (const f of this.lyssnare) f();
  }

  // igang är sant när ljudet spelar.
  igang(): boolean {
    return !!this.ctx && this.ctx.state === "running";
  }

  // nar anropar f när ljudet har startat (eller direkt, om det har det).
  nar(f: () => void): void {
    if (this.ctx) f();
    else this.lyssnare.push(f);
  }

  get pa(): boolean {
    return this.inst.pa;
  }

  get volym(): number {
    return this.inst.volym;
  }

  // sattPa sätter på eller stänger av ljudet, och sparar valet.
  sattPa(pa: boolean): void {
    this.inst.pa = pa;
    this.spara();
  }

  // sattVolym sätter huvudvolymen, från 0 till 1, och sparar den.
  sattVolym(v: number): void {
    this.inst.volym = Math.max(0, Math.min(1, v));
    this.spara();
  }

  private malvolym(): number {
    return this.inst.pa ? this.inst.volym : 0;
  }

  private spara(): void {
    try {
      localStorage.setItem(lagringsnyckel, JSON.stringify(this.inst));
    } catch {
      // privat läge: valet gäller bara den här sidan
    }
    if (this.ctx && this.huvud) this.glid(this.huvud.gain, this.malvolym(), 0.2);
  }

  // nu är ljudets klocka i sekunder, eller 0 utan ljud.
  nu(): number {
    return this.ctx?.currentTime ?? 0;
  }

  // glid ändrar ett värde mjukt till mal under sek sekunder.
  glid(p: AudioParam, mal: number, sek: number): void {
    if (!this.ctx) return;
    const t = this.ctx.currentTime;
    p.cancelScheduledValues(t);
    p.setValueAtTime(p.value, t);
    p.linearRampToValueAtTime(mal, t + Math.max(0.01, sek));
  }

  // grupp skapar en väg till högtalarna med egen styrka, som spelet kan
  // skicka en sorts ljud genom, som musiken, och reglera för sig.
  grupp(styrka = 1): GainNode | null {
    if (!this.ctx || !this.huvud) return null;
    const g = this.ctx.createGain();
    g.gain.value = styrka;
    g.connect(this.huvud);
    return g;
  }

  // kanal skapar en väg till högtalarna (eller genom en grupp) med styrka,
  // filter och panorering.
  kanal(genom?: AudioNode): Kanal | null {
    if (!this.ctx || !this.huvud) return null;
    const c = this.ctx;
    const k: Kanal = { in: c.createGain(), styrka: c.createGain(), filter: c.createBiquadFilter(), pan: c.createStereoPanner() };
    k.filter.type = "lowpass";
    k.filter.frequency.value = 20000;
    k.in.connect(k.filter).connect(k.styrka).connect(k.pan).connect(genom ?? this.huvud);
    return k;
  }

  // ton spelar en ton med instrumentet, från tiden nar (ljudets klocka) i
  // langd sekunder, till kanalen (eller direkt till högtalarna).
  ton(inst: Instrument, hz: number, nar: number, langd: number, till?: AudioNode, styrka = 1): void {
    if (!this.ctx || !this.huvud || hz <= 0) return;
    const c = this.ctx;
    const o = c.createOscillator();
    o.type = inst.vag;
    o.frequency.value = hz;
    if (inst.vibrato > 0) {
      const lfo = c.createOscillator();
      const djup = c.createGain();
      lfo.frequency.value = inst.vibrato;
      djup.gain.value = hz * 0.006;
      lfo.connect(djup).connect(o.frequency);
      lfo.start(nar);
      lfo.stop(nar + langd + inst.slapp + 0.05);
    }
    const f = c.createBiquadFilter();
    f.type = "lowpass";
    f.frequency.value = inst.filter;
    const g = c.createGain();
    const topp = inst.styrka * styrka;
    g.gain.setValueAtTime(0, nar);
    g.gain.linearRampToValueAtTime(topp, nar + inst.attack);
    g.gain.setValueAtTime(topp, nar + Math.max(inst.attack, langd));
    g.gain.exponentialRampToValueAtTime(0.0001, nar + Math.max(inst.attack, langd) + inst.slapp);
    o.connect(f).connect(g).connect(till ?? this.huvud);
    o.start(nar);
    o.stop(nar + Math.max(inst.attack, langd) + inst.slapp + 0.05);
  }

  // klocka slår ett slag på en klocka: en grundton med övertoner som
  // klingar länge, som en kyrkklocka.
  klocka(hz: number, nar: number, styrka: number, till?: AudioNode): void {
    if (!this.ctx || !this.huvud) return;
    const c = this.ctx;
    for (const [mult, del, klang] of [[0.5, 0.6, 5], [1, 1, 4], [1.19, 0.5, 2.5], [1.5, 0.45, 2], [2, 0.35, 1.6], [2.74, 0.2, 1.1]]) {
      const o = c.createOscillator();
      o.type = "sine";
      o.frequency.value = hz * mult;
      const g = c.createGain();
      g.gain.setValueAtTime(0, nar);
      g.gain.linearRampToValueAtTime(styrka * del * 0.3, nar + 0.008);
      g.gain.exponentialRampToValueAtTime(0.0001, nar + klang);
      o.connect(g).connect(till ?? this.huvud);
      o.start(nar);
      o.stop(nar + klang + 0.05);
    }
  }

  // brus spelar filtrerat brus: ett kort ljud med typ och frekvens, från
  // nar i langd sekunder.
  brus(typ: BiquadFilterType, hz: number, nar: number, langd: number, styrka: number, till?: AudioNode): void {
    if (!this.ctx || !this.huvud || !this.brusbuffer) return;
    const c = this.ctx;
    const s = c.createBufferSource();
    s.buffer = this.brusbuffer;
    const f = c.createBiquadFilter();
    f.type = typ;
    f.frequency.value = hz;
    const g = c.createGain();
    g.gain.setValueAtTime(0, nar);
    g.gain.linearRampToValueAtTime(styrka, nar + Math.min(0.01, langd / 4));
    g.gain.exponentialRampToValueAtTime(0.0001, nar + langd);
    s.connect(f).connect(g).connect(till ?? this.huvud);
    s.start(nar, Math.random());
    s.stop(nar + langd + 0.05);
  }

  // riktning ger en väg till högtalarna (eller genom en grupp) från ett
  // håll, -1 (vänster) till 1 (höger), med styrkan, för ett ljud som hörs
  // därifrån. Vägen kopplas bort efter sek sekunder.
  riktning(pan: number, styrka: number, genom?: AudioNode, sek = 5): AudioNode | undefined {
    if (!this.ctx || !this.huvud) return undefined;
    const p = this.ctx.createStereoPanner();
    p.pan.value = Math.max(-1, Math.min(1, pan));
    const g = this.ctx.createGain();
    g.gain.value = styrka;
    g.connect(p).connect(genom ?? this.huvud);
    // Vägen kopplas bort när ljuden i den har klingat ut.
    window.setTimeout(() => p.disconnect(), sek * 1000);
    return g;
  }

  // glidton spelar en ton som glider från hz till slutHz, som ett rop
  // eller ett slag på en puka.
  glidton(vag: OscillatorType, hz: number, slutHz: number, nar: number, langd: number, styrka: number, filter: number, till?: AudioNode): void {
    if (!this.ctx || !this.huvud) return;
    const c = this.ctx;
    const o = c.createOscillator();
    o.type = vag;
    o.frequency.setValueAtTime(hz, nar);
    o.frequency.exponentialRampToValueAtTime(Math.max(1, slutHz), nar + langd);
    const f = c.createBiquadFilter();
    f.type = "lowpass";
    f.frequency.value = filter;
    const g = c.createGain();
    g.gain.setValueAtTime(0, nar);
    g.gain.linearRampToValueAtTime(styrka, nar + 0.01);
    g.gain.exponentialRampToValueAtTime(0.0001, nar + langd);
    o.connect(f).connect(g).connect(till ?? this.huvud);
    o.start(nar);
    o.stop(nar + langd + 0.05);
  }

  // tonslinga spelar toner utan slut, lågt filtrerade (filter Hz), till
  // kanalen: ett drön. Den ger styrkan att ändra, och en funktion som
  // stänger av den.
  tonslinga(hz: number[], vag: OscillatorType, till: AudioNode, filter = 500): { styrka: GainNode; stopp: () => void } | null {
    if (!this.ctx) return null;
    const c = this.ctx;
    const g = c.createGain();
    g.gain.value = 0;
    const f = c.createBiquadFilter();
    f.type = "lowpass";
    f.frequency.value = filter;
    f.connect(g).connect(till);
    const osc = hz.map((h) => {
      const o = c.createOscillator();
      o.type = vag;
      o.frequency.value = h;
      o.connect(f);
      o.start();
      return o;
    });
    return { styrka: g, stopp: () => osc.forEach((o) => o.stop()) };
  }

  // brusslinga spelar brus utan slut, filtrerat, till kanalen. Den ger
  // styrkan att ändra, och en funktion som stänger av den.
  brusslinga(typ: BiquadFilterType, hz: number, q: number, till: AudioNode): { styrka: GainNode; filter: BiquadFilterNode; stopp: () => void } | null {
    if (!this.ctx || !this.brusbuffer) return null;
    const c = this.ctx;
    const s = c.createBufferSource();
    s.buffer = this.brusbuffer;
    s.loop = true;
    const f = c.createBiquadFilter();
    f.type = typ;
    f.frequency.value = hz;
    f.Q.value = q;
    const g = c.createGain();
    g.gain.value = 0;
    s.connect(f).connect(g).connect(till);
    s.start();
    return { styrka: g, filter: f, stopp: () => s.stop() };
  }
}

// Fras är en fras ur ett stycke: melodin och ett ackord per takt.
export type Fras = { melodi: string; ackord: string };

// Stycke är ett stycke att spela i fraser: tempot i slag per minut,
// slagen per takt och instrumenten.
export type Stycke = {
  tempo: number;
  takt: number;
  melodi: string;
  bas: string;
  ackompanjemang: string;
  ordning: string; // i_tur eller slump
  fraser: Fras[];
};

// Spelare spelar ett stycke fras för fras till en kanal, tills det
// stoppas: i tur och ordning från början varje gång det börjar, eller i
// slumpad ordning. Tonerna läggs ut lite i förväg, så
// att de kommer i takt även när fliken har mycket att göra.
export class Spelare {
  private timer: number | undefined;
  private fraslut = 0; // när nuvarande fras slutar, i ljudets klocka
  private tystFran = Infinity; // ingen ton som börjar efter det spelas
  private frasNr = 0; // nästa fras i tur och ordning

  constructor(
    private ljud: Ljud,
    private stycke: Stycke,
    private instrument: Record<string, Instrument>,
    private ackord: Record<string, string[]>,
    private kanal: Kanal,
  ) {}

  spelar(): boolean {
    return this.timer !== undefined;
  }

  // starta börjar spela med en takts upptakt.
  starta(): void {
    if (this.timer !== undefined) return;
    this.tystFran = Infinity;
    this.frasNr = 0;
    this.fraslut = this.ljud.nu() + 0.1;
    const tick = () => {
      if (this.ljud.nu() > this.tystFran) {
        this.stoppa(0);
        return;
      }
      if (this.fraslut - this.ljud.nu() < 1.5) this.laggUt();
      this.timer = window.setTimeout(tick, 250);
    };
    tick();
  }

  // stoppa slutar spela. Med efter > 0 tonar inget nytt in, och det som
  // klingar klingar ut; med 0 tystnar det mitt i takten.
  stoppa(efter: number): void {
    if (this.timer !== undefined) window.clearTimeout(this.timer);
    this.timer = undefined;
    this.tystFran = this.ljud.nu() + efter;
  }

  // enFras spelar nästa fras en gång, utan att börja spela stycket, och
  // säger hur många sekunder den varar.
  enFras(): number {
    this.tystFran = Infinity;
    this.fraslut = this.ljud.nu() + 0.1;
    const start = this.fraslut;
    this.laggUt();
    return this.fraslut - start;
  }

  private laggUt(): void {
    const s = this.stycke;
    const nr = s.ordning === "slump" ? Math.floor(Math.random() * s.fraser.length) : this.frasNr++ % s.fraser.length;
    const fras = s.fraser[nr];
    const sekPerSlag = 60 / s.tempo;
    const start = this.fraslut;
    const mel = this.instrument[s.melodi];
    const { toner, slag } = lasTakter(fras.melodi);
    for (const t of toner) {
      this.ton(mel, frekvens(t.namn), start + t.start * sekPerSlag, t.langd * sekPerSlag * 0.92);
    }
    // Ackorden: basen på första slaget, de andra tonerna på de andra.
    const bas = this.instrument[s.bas];
    const ack = s.ackompanjemang ? this.instrument[s.ackompanjemang] : undefined;
    if (fras.ackord.trim()) fras.ackord.split("|").forEach((namn, takt) => {
      const toner = this.ackord[namn.trim()];
      if (!toner) return;
      const t0 = start + takt * s.takt * sekPerSlag;
      if (bas) this.ton(bas, frekvens(toner[0]), t0, sekPerSlag * 0.9);
      if (!ack) return;
      for (let slag = 1; slag < s.takt; slag++) {
        for (const n of toner.slice(1)) this.ton(ack, frekvens(n), t0 + slag * sekPerSlag, sekPerSlag * 0.5, 0.7);
      }
    });
    this.fraslut = start + slag * sekPerSlag;
  }

  private ton(inst: Instrument | undefined, hz: number, nar: number, langd: number, styrka = 1): void {
    if (inst && nar < this.tystFran) this.ljud.ton(inst, hz, nar, langd, this.kanal.in, styrka);
  }
}
