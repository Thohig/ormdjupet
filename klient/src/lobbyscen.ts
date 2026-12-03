// Lobbyn som trappans topp (docs/lobbyn.md, docs/introscenen.md):
// vandraren står ensam överst i trappan ner i djupet, i kappa och luva med
// skölden på ryggen och facklan i vänster hand, och kameran står bakom
// henom och tittar ner. Trappan går ner genom djupets **lager**, ett för
// några av nivåerna, var och en i sitt tema med temats murar, golv, dekor
// och ljus: en väggfackla där det finns murar, annars skenet från det som
// lyser. Längre ner syns bara skenet. Då och då sjunker kameran ner till
// ett lager och stiger igen.
//
// Vilket tema varje lager har och var dekoren står lottas ur fröet (sattFro),
// så att samma frö ger samma trappa. Vandraren väntar inte stilla: hen
// höjer facklan mot trappan, vänder huvudet och flyttar vikten. När
// vandringen börjar går hen ner för trappan. Scenen ritas bara medan den
// syns. Färgerna och ljuset står i data/kartan.json (lobbyn) och
// data/lobbyn.json.
import * as THREE from "three";
import { mergeGeometries } from "three/examples/jsm/utils/BufferGeometryUtils.js";
import djupet from "../../data/djupet.json";
import kartan from "../../data/kartan.json";
import lobbyn from "../../data/lobbyn.json";
import { dekorDelar } from "./dekor";
import { byggGlimt, type Glimt, type Glimttyp } from "./lobbyglimtar";
import { jord, kullersten, murverk, sken, stengolv } from "./grund/stil";
import * as M from "./modeller";

const K = kartan.kartan;
const L = K.lobbyn;
const LB = lobbyn.lobbyn;
const TEMAFARG = K.farger.teman as Record<string, { golv: string; mur: string; golv_monster: string; mur_monster: string }>;
const DEKOR = K.farger.dekor as Record<string, string[]>;
const SKEN = K.farger.sken as Record<string, string>;
const DEKORTYPER = djupet.djupet.dekortyper as Record<string, { hog?: boolean; lyser?: number }>;
const TEMAN = djupet.djupet.teman as unknown as { id: string; dekor: { typer: Record<string, number> } }[];
const NIVATEMAN = djupet.djupet.nivaer.teman as unknown as Record<string, number>[];
const LJUS = LB.ljus as Record<string, { farg: string; styrka: number; fackla: boolean }>;
const GLIMTAR = LB.glimtar.typer as Glimttyp[];

// Forsmak är det spelet säger om vandringen som väntar (forsmak.go):
// fröet, temat på varje lager, och varelserna och fällorna som finns där.
export type Forsmak = { fro: number; teman: string[]; varelser: string[]; fallor: string[] };

// Lobbyvandrare är det scenen behöver veta om vandraren: namnet.
export type Lobbyvandrare = { namn: string };

type Figur = {
  grupp: THREE.Group;
  figur: M.Figur;
  laga: THREE.Sprite;
  ljus: THREE.PointLight;
  facklan: THREE.Group;
};

// Ett lager i trappan: temat, var avsatsen överst börjar (y och z), och
// det som lyser där.
// Ljuset har lagret inte självt: de närmaste lagren lånar scenens få ljus
// (lagerljus), så att ljusen inte blir fler än shadern klarar fort.
type Lager = { tema: string; y: number; z: number; ljusVid: THREE.Vector3; laga?: THREE.Sprite; grupp: THREE.Group };

// LAGERLJUS är hur många lager som lyser samtidigt, de närmast kameran.
const LAGERLJUS = 3;

// Trappans mått, i rutor.
const T = LB.trappan;
const BRED = T.bredd;
const MURX = BRED / 2 + 0.25; // murarnas mitt
const AVSATS = T.avsats; // avsatsen i varje lager, före trappstegen
const LAGERLANGD = AVSATS + T.steg_per_lager * T.steg_djup;
const LAGERFALL = T.steg_per_lager * T.steg_hojd;
const BREDSKARM = 1100; // från den bredden står lobbyn till höger om scenen (stil.css)

// Där vandraren står, på den översta avsatsen, med ryggen mot kameran.
const PLATS = new THREE.Vector3(-0.45, 0, 1.2);
// Kameran står bakom och ovanför och tittar ner i trappan.
const KAMERA = new THREE.Vector3(0.55, 3.9, 7.6);
const SIKT = new THREE.Vector3(0.1, -2.6, -7);
// Vid ett lager står kameran närmare, ovanför lagrets avsats.
const BESOK = new THREE.Vector3(0.6, 1.8, 2.4);
const BESOK_SIKT = new THREE.Vector3(-0.1, 0.1, -2.0);

const mjuk = (x: number) => x * x * (3 - 2 * x);

// fro32 är en liten slump med eget frö (mulberry32).
function fro32(fro: number): () => number {
  let s = fro >>> 0;
  return () => {
    s = (s + 0x6d2b79f5) | 0;
    let t = Math.imul(s ^ (s >>> 15), 1 | s);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// lotta väljer en nyckel efter vikterna.
function lotta(r: () => number, vikter: Record<string, number>): string {
  const par = Object.entries(vikter).filter(([, v]) => v > 0);
  let s = r() * par.reduce((a, [, v]) => a + v, 0);
  for (const [k, v] of par) {
    s -= v;
    if (s < 0) return k;
  }
  return par[par.length - 1]?.[0] ?? "";
}

// golvMonster och murMonster ger texturen för temats golv och murar, som
// på kartan.
function golvMonster(m: string): THREE.Texture {
  if (m === "kullersten") return kullersten();
  if (m === "jord") return jord();
  return stengolv();
}
function murMonster(m: string): THREE.Texture {
  return m === "berg" ? stengolv() : murverk();
}

// slaIhop slår ihop näten i gruppen till ett per material, så att ett lager
// ritas med några få anrop i stället för ett för varje låda och del.
function slaIhop(g: THREE.Group) {
  g.updateMatrixWorld(true);
  const per = new Map<THREE.Material, THREE.BufferGeometry[]>();
  const naten: THREE.Mesh[] = [];
  g.traverse((o) => {
    if (!(o instanceof THREE.Mesh) || Array.isArray(o.material)) return;
    const geo = (o.geometry.index ? o.geometry.toNonIndexed() : o.geometry.clone()).applyMatrix4(o.matrixWorld);
    for (const namn of Object.keys(geo.attributes)) if (!["position", "normal", "uv"].includes(namn)) geo.deleteAttribute(namn);
    if (!geo.getAttribute("uv")) return;
    const lista = per.get(o.material) ?? [];
    lista.push(geo);
    per.set(o.material, lista);
    naten.push(o);
  });
  const nya: THREE.Mesh[] = [];
  for (const [m, lista] of per) {
    const hel = mergeGeometries(lista);
    if (!hel) return; // lämna lagret som det är
    nya.push(new THREE.Mesh(hel, m));
  }
  for (const o of naten) o.removeFromParent();
  g.add(...nya);
}

export class Lobbyscen {
  readonly yta: HTMLDivElement;
  private canvas = document.createElement("canvas");
  private skyltar = document.createElement("div");
  private renderer: THREE.WebGLRenderer;
  private scene = new THREE.Scene();
  private kamera = new THREE.PerspectiveCamera(42, 1, 0.1, 60);
  private vandraren: Figur;
  private lagerljus: THREE.PointLight[] = [];
  // glimtljus är ljuset glimtarna lånar, som alltid finns i scenen.
  private glimtljus = new THREE.PointLight(0xffffff, 0, 4, 1.4);
  private skylt = document.createElement("div");
  private damm: THREE.Points;
  private lager: Lager[] = [];
  private trappan = new THREE.Group();
  private material = new Map<string, THREE.Material>();
  private fro = -1;
  private teman: string[] | null = null; // temana från spelet (forsmak), annars lottade
  // Kamerans besök: vilket lager, när det började, hur länge kameran
  // stannar och glimten som händer där. Lager 0 är det översta, som syns
  // utan att kameran rör sig.
  private besok: { lager: number; start: number; stanna: number; typ: Glimttyp | null; glimt: Glimt | null } | null = null;
  private forsmak: Forsmak | null = null;
  // ljud spelar en glimts ljud, med styrkan 0–1 (ljuden.ts).
  ljud: ((sort: string, styrka: number) => void) | null = null;
  private nastaBesok = 0;
  private besokNr = 0;
  private slump: () => number = Math.random;
  private syns = false;
  private igang = false;
  private ner: { start: number; ms: number; klar: () => void } | null = null;
  private tider: number[] = [];
  private forra = 0;

  constructor(yta: HTMLDivElement) {
    this.yta = yta;
    this.canvas.className = "lobbycanvas";
    this.skyltar.className = "lobbyskyltar";
    yta.append(this.canvas, this.skyltar);
    this.renderer = new THREE.WebGLRenderer({ canvas: this.canvas, antialias: true });
    // Scenen fyller hela fönstret med murar och lager bakom varandra, så
    // den ritas i högst 1,25 bildpunkter per punkt: den är mörk och full
    // av dimma, och det skarpa namnet står i HTML. Utan grafikkort tog en
    // bildruta 100 ms med 2 och 67 ms med 1,25 (docs/introscenen.md).
    // Den som har ett bra grafikkort får den skarp (docs/punkterna.md,
    // T5): se rita.
    this.renderer.setPixelRatio(Math.min(LB.skarpa.bildpunkter[0], window.devicePixelRatio || 1));
    const mork = new THREE.Color(L.mork);
    this.scene.background = mork;
    this.scene.fog = new THREE.Fog(mork, LB.dimma[0], LB.dimma[1]);
    this.byggToppen();
    this.scene.add(this.trappan);
    for (let i = 0; i < LAGERLJUS; i++) this.lagerljus.push(new THREE.PointLight(0xffa64a, 0, 7, 1.4));
    this.scene.add(...this.lagerljus, this.glimtljus);
    this.damm = this.byggDamm();
    this.scene.add(this.damm);
    this.vandraren = this.byggVandraren();
    this.skylt.className = "skylt";
    this.skylt.style.color = LB.vandraren.farg;
    this.skyltar.append(this.skylt);
    this.sattFro(Math.floor(Math.random() * 0x7fffffff));
    document.addEventListener("visibilitychange", () => this.starta());
    // Webbläsarprovet når scenen genom ytan.
    (yta as HTMLDivElement & { scenen?: Lobbyscen }).scenen = this;
  }

  // --- Scenen ---------------------------------------------------------

  private mat(namn: string, gor: () => THREE.Material): THREE.Material {
    let m = this.material.get(namn);
    if (!m) {
      m = gor();
      this.material.set(namn, m);
    }
    return m;
  }

  // lada lägger en låda med texturen upprepad efter storleken.
  private lada(g: THREE.Object3D, w: number, h: number, d: number, m: THREE.Material, x: number, y: number, z: number, upprepa = 1) {
    const geo = new THREE.BoxGeometry(w, h, d);
    const uv = geo.getAttribute("uv") as THREE.BufferAttribute;
    for (let i = 0; i < uv.count; i++) uv.setXY(i, uv.getX(i) * Math.max(w, d) * upprepa, uv.getY(i) * h * upprepa);
    const mesh = new THREE.Mesh(geo, m);
    mesh.position.set(x, y, z);
    g.add(mesh);
    return mesh;
  }

  // byggToppen bygger avsatsen överst, där vandraren står, i salarnas sten.
  private byggToppen() {
    const t = TEMAFARG.salarna;
    const sten = new THREE.MeshLambertMaterial({ color: t.golv, map: stengolv() });
    const mur = new THREE.MeshLambertMaterial({ color: t.mur, map: murverk() });
    this.lada(this.scene, BRED + 1, 0.4, 9, sten, 0, -0.2, 4.5);
    this.lada(this.scene, 0.5, 2.2, 9, mur, -MURX, 0.7, 4.5, 0.6);
    this.lada(this.scene, 0.5, 2.2, 9, mur, MURX, 0.7, 4.5, 0.6);
    // En svag, kall dager uppifrån bakom vandraren, och nästan inget annat.
    const dager = new THREE.DirectionalLight(L.dager, L.dager_styrka);
    dager.position.set(-1, 5, 5);
    this.scene.add(dager, new THREE.HemisphereLight(L.dager, L.mork, 0.25));
  }

  // sattFro bygger trappan för fröet: lagrens teman och dekor. teman är
  // lagrens teman när spelet säger dem (forsmak), annars lottas de.
  sattFro(fro: number, teman: string[] | null = null) {
    if (fro === this.fro && JSON.stringify(teman) === JSON.stringify(this.teman)) return;
    this.fro = fro;
    this.teman = teman;
    this.slump = fro32(fro ^ 0x5bd1e995);
    this.byggTrappan();
    this.nastaBesok = 0;
  }

  // byggTrappan bygger lagren ner i djupet.
  private byggTrappan() {
    this.slutaBesok();
    for (const l of this.lager) this.trappan.remove(l.grupp);
    this.lager = [];
    const r = fro32(this.fro);
    let y = 0, z = 0;
    LB.nivaer.forEach((niva, i) => {
      const tema = this.teman?.[i] || lotta(r, NIVATEMAN[Math.min(niva, NIVATEMAN.length) - 1] ?? { salarna: 1 });
      const l = this.byggLager(tema, y, z, r);
      this.lager.push(l);
      this.trappan.add(l.grupp);
      y -= LAGERFALL;
      z -= LAGERLANGD;
    });
  }

  // byggLager bygger ett lager: avsatsen, trappstegen, murarna längs dem,
  // dekoren och ljuset.
  private byggLager(tema: string, y: number, z: number, r: () => number): Lager {
    const g = new THREE.Group();
    const f = TEMAFARG[tema] ?? TEMAFARG.salarna;
    const golv = this.mat("golv" + tema, () => new THREE.MeshLambertMaterial({ color: f.golv, map: golvMonster(f.golv_monster) }));
    const mur = this.mat("mur" + tema, () => new THREE.MeshLambertMaterial({ color: f.mur, map: murMonster(f.mur_monster) }));
    // Avsatsen, och trappstegen ner till nästa lager.
    this.lada(g, BRED, 0.4, AVSATS, golv, 0, y - 0.2, z - AVSATS / 2);
    for (let i = 0; i < T.steg_per_lager; i++) {
      const sy = y - (i + 1) * T.steg_hojd;
      this.lada(g, BRED, 0.4, T.steg_djup, golv, 0, sy - 0.2, z - AVSATS - (i + 0.5) * T.steg_djup);
    }
    // Murarna längs lagret, låga nog att se över ner i nästa.
    const mitt = z - LAGERLANGD / 2;
    const murhojd = LAGERFALL + 2.2;
    for (const s of [-1, 1]) this.lada(g, 0.5, murhojd, LAGERLANGD, mur, s * MURX, y + 1.6 - murhojd / 2, mitt, 0.6);

    // Dekoren ur temats sorter, en del mot murarna och en del på golvet.
    // Ett lager utan väggfackla får alltid något som lyser.
    const ljusDef = LJUS[tema] ?? LJUS.salarna;
    const typer = TEMAN.find((t) => t.id === tema)?.dekor.typer ?? {};
    const antal = LB.dekor[0] + Math.floor(r() * (LB.dekor[1] - LB.dekor[0] + 1));
    const valda: string[] = [];
    if (!ljusDef.fackla) {
      const lysande = Object.keys(typer).filter((t) => SKEN[t]);
      if (lysande.length) valda.push(lysande[Math.floor(r() * lysande.length)]);
    }
    while (valda.length < antal && Object.keys(typer).length) valda.push(lotta(r, typer));
    let skenVid: THREE.Vector3 | null = null;
    valda.forEach((typ, i) => {
      const hog = !!DEKORTYPER[typ]?.hog;
      const sida = i % 2 === 0 ? -1 : 1;
      const d = this.dekor(typ, hog);
      // Längs lagret: mest på avsatsen, där kameran tittar, och ibland
      // vid de första trappstegen.
      const dz = 0.6 + r() * (AVSATS + 0.4);
      const steg = Math.max(0, Math.min(T.steg_per_lager, Math.ceil((dz - AVSATS) / T.steg_djup)));
      const dy = y - steg * T.steg_hojd;
      if (hog) {
        d.position.set(sida * (MURX - 0.25), dy, z - dz);
        d.rotation.y = sida < 0 ? Math.PI / 2 : -Math.PI / 2;
      } else {
        d.position.set(sida * (BRED / 2 - 0.4 - r() * 0.2), dy, z - dz);
        d.rotation.y = r() * Math.PI * 2;
      }
      g.add(d);
      if (!skenVid && SKEN[typ]) skenVid = d.position.clone().add(new THREE.Vector3(-sida * 0.5, 0.7, 0));
    });

    // Ljuset: en väggfackla på vänster mur vid avsatsen, eller skenet från
    // det som lyser.
    const ljus = new THREE.Vector3();
    let laga: THREE.Sprite | undefined;
    if (ljusDef.fackla) {
      const fx = -MURX + 0.32, fy = y + 1.25, fz = z - AVSATS * 0.5;
      const jarn = this.mat("jarn", () => new THREE.MeshLambertMaterial({ color: 0x2e2a27 }));
      const tra = this.mat("skaft", () => new THREE.MeshLambertMaterial({ color: 0x5a3e24 }));
      this.lada(g, 0.12, 0.06, 0.12, jarn, fx - 0.04, fy - 0.12, fz);
      const skaft = new THREE.Mesh(new THREE.CylinderGeometry(0.03, 0.025, 0.36, 6), tra);
      skaft.position.set(fx, fy, fz);
      skaft.rotation.z = -0.3;
      g.add(skaft);
      laga = new THREE.Sprite(new THREE.SpriteMaterial({ map: sken(), color: K.farger.flamma, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending }));
      laga.position.set(fx + 0.07, fy + 0.25, fz);
      laga.scale.setScalar(0.4);
      g.add(laga);
      ljus.set(fx + 0.4, fy + 0.2, fz);
    } else {
      ljus.copy(skenVid ?? new THREE.Vector3(0, y + 1, z - LAGERLANGD / 2));
    }
    slaIhop(g);
    return { tema, y, z, ljusVid: ljus, laga, grupp: g };
  }

  // dekor bygger en sak ur dekor.ts, med mitten i origo, eller med ryggen
  // mot en mur i origo och framsidan mot +z när den är hög. Det som lyser
  // syns genom mörkret och dimman.
  private dekor(typ: string, hog: boolean): THREE.Group {
    const delar = new Map<string, THREE.BufferGeometry[]>();
    dekorDelar(delar, { x: 0, y: 0, hog, h: 0, v: 0, t: typ }, 0, 0);
    const g = new THREE.Group();
    const farger = DEKOR[typ] ?? ["#808080"];
    for (const [k, lista] of delar) {
      const nr = +k.split(":")[1];
      const farg = farger[Math.min(nr, farger.length - 1)];
      const lyser = nr === 1 && !!SKEN[typ];
      const m = this.mat((lyser ? "lys" : "dekor") + farg, () => (lyser ? new THREE.MeshBasicMaterial({ color: farg, fog: false }) : new THREE.MeshLambertMaterial({ color: farg })));
      for (const geo of lista) {
        const mesh = new THREE.Mesh(geo, m);
        mesh.position.set(-0.5, 0, hog ? -1 : -0.5);
        g.add(mesh);
      }
    }
    g.scale.setScalar(1.3);
    return g;
  }

  // byggDamm är dammet som svävar sakta i luften över trappan.
  private byggDamm(): THREE.Points {
    const antal = 200;
    const p = new Float32Array(antal * 3);
    for (let i = 0; i < antal; i++) {
      p[i * 3] = (Math.random() - 0.5) * BRED;
      p[i * 3 + 1] = Math.random() * 3 - 1.4;
      p[i * 3 + 2] = Math.random() * 7 - 4;
    }
    const g = new THREE.BufferGeometry();
    g.setAttribute("position", new THREE.BufferAttribute(p, 3));
    const m = new THREE.PointsMaterial({ color: 0xd8c8a8, size: 0.025, transparent: true, opacity: 0.45, depthWrite: false });
    return new THREE.Points(g, m);
  }

  // byggVandraren bygger vandraren med facklan i vänster hand: ett skaft,
  // en låga och ett ljus, i en egen grupp som kan höjas.
  private byggVandraren(): Figur {
    const farg = LB.vandraren.farg;
    const figur = M.miniatyr(M.vandrare("vandraren", farg), farg);
    const grupp = new THREE.Group();
    grupp.add(figur.grupp);
    grupp.position.copy(PLATS);
    grupp.rotation.y = Math.PI; // mot trappan, -z
    const facklan = new THREE.Group();
    facklan.position.set(0.34, 0.75, 0.12);
    const skaft = new THREE.Mesh(new THREE.CylinderGeometry(0.03, 0.025, 0.42, 6), new THREE.MeshLambertMaterial({ color: 0x5a3e24 }));
    skaft.position.set(0, 0.2, 0);
    skaft.rotation.z = -0.25;
    const laga = new THREE.Sprite(new THREE.SpriteMaterial({ map: sken(), color: K.farger.flamma, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending }));
    laga.position.set(0.06, 0.47, 0);
    laga.scale.setScalar(0.42);
    const ljus = new THREE.PointLight(0xffa64a, 0, 6, 1.5);
    ljus.position.set(0.06, 0.55, 0.18);
    facklan.add(skaft, laga, ljus);
    grupp.add(facklan);
    this.scene.add(grupp);
    return { grupp, figur, laga, ljus, facklan };
  }

  // hojdVid ger golvets höjd i trappan vid z.
  private hojdVid(z: number): number {
    if (z >= 0) return 0;
    const lager = Math.floor(-z / LAGERLANGD);
    const inne = -z - lager * LAGERLANGD;
    const steg = inne <= AVSATS ? 0 : Math.min(T.steg_per_lager, Math.ceil((inne - AVSATS) / T.steg_djup));
    return -lager * LAGERFALL - steg * T.steg_hojd;
  }

  // --- Läget ----------------------------------------------------------

  // uppdatera ställer vandraren efter lobbyn: namnet under figuren.
  uppdatera(v: Lobbyvandrare) {
    if (this.skylt.textContent !== v.namn) this.skylt.textContent = v.namn;
  }

  // visa sätter på och av scenen, när lobbyn syns eller inte.
  visa(pa: boolean) {
    this.syns = pa;
    this.starta();
  }

  // gaNer låter vandraren gå ner för trappan på ms millisekunder.
  gaNer(ms: number): Promise<void> {
    return new Promise((klar) => {
      this.slutaBesok();
      this.ner = { start: performance.now(), ms, klar };
      this.syns = true;
      this.starta();
    });
  }

  // besokLager låter kameran sjunka till lager i nu, för webbläsarprovet.
  // besokLager låter kameran sjunka till lager i nu, med glimten id om
  // den ges, för webbläsarprovet.
  besokLager(i: number, id = "") {
    if (i < 0 || i >= this.lager.length) return;
    this.slutaBesok();
    const typ = GLIMTAR.find((g) => g.id === id) ?? null;
    this.besok = { lager: i, start: performance.now(), stanna: LB.kameran.stanna_sek * 1000, typ, glimt: null };
  }

  // sattForsmak tar emot det spelet säger om vandringen som väntar: lagrens
  // teman, och vilka varelser och fällor glimtarna får visa.
  sattForsmak(f: Forsmak | null) {
    this.forsmak = f;
    if (f) this.sattFro(f.fro, f.teman.length ? f.teman : null);
  }

  // lage är det webbläsarprovet läser: namnet under vandraren, lagrens
  // teman och hur lång tid en bildruta tar (median, i ms).
  lage() {
    const t = [...this.tider].sort((a, b) => a - b);
    return {
      vandraren: this.skylt.textContent ?? "",
      fro: this.fro,
      lager: this.lager.map((l) => l.tema),
      glimt: this.besok ? { lager: this.besok.lager, typ: this.besok.typ?.id ?? "", pagar: !!this.besok.glimt } : null,
      ms: t.length ? t[Math.floor(t.length / 2)] : 0,
    };
  }

  // --- Ritningen ------------------------------------------------------

  private starta() {
    if (this.igang || !this.syns || document.hidden) return;
    this.igang = true;
    this.forra = 0;
    requestAnimationFrame((t) => this.rita(t));
  }

  // valjGlimt lottar nästa glimt ur fröets slump, bland dem som finns i
  // försmaken när spelet har sagt vad som väntar. Var tom_var:e gång blir
  // det ingen, bara kameran som sjunker till ett lager.
  private valjGlimt(): { typ: Glimttyp | null; lager: number } {
    const n = this.lager.length;
    if (LB.kameran.tom_var > 0 && this.besokNr % LB.kameran.tom_var === 0) {
      return { typ: null, lager: 1 + Math.floor(this.slump() * Math.max(1, n - 1)) };
    }
    const f = this.forsmak;
    const mojliga = GLIMTAR.filter(
      (g) => g.lager[0] < n && (!f || ((!g.varelse || f.varelser.includes(g.varelse)) && (!g.falla || f.fallor.includes(g.falla)))),
    );
    let s = this.slump() * mojliga.reduce((a, g) => a + g.vikt, 0);
    const typ = mojliga.find((g) => (s -= g.vikt) < 0) ?? mojliga[0] ?? null;
    if (!typ) return { typ: null, lager: Math.min(1, n - 1) };
    const fran = typ.lager[0], till = Math.min(n - 1, typ.lager[1]);
    return { typ, lager: fran + Math.floor(this.slump() * (till - fran + 1)) };
  }

  private slutaBesok() {
    if (this.besok?.glimt) this.scene.remove(this.besok.glimt.grupp);
    this.glimtljus.intensity = 0;
    this.scene.add(this.glimtljus);
    this.besok = null;
  }

  // kameran ställer kameran: i vila bakom vandraren, eller på väg ner
  // till ett lager, där den stannar medan glimten pågår och sedan stiger
  // igen. Den ger hur mycket kameran skakar.
  private kameran(t: number): number {
    const s = t / 1000;
    const vila = new THREE.Vector3(KAMERA.x + Math.sin(s * 0.13) * 0.2, KAMERA.y + Math.sin(s * 0.09) * 0.06, KAMERA.z);
    let f = 0;
    let mal = new THREE.Vector3();
    let malSikt = new THREE.Vector3();
    let skak = 0;
    if (!this.nastaBesok) this.nastaBesok = t + LB.glimtar.forsta_sek * 1000;
    if (!this.besok && !this.ner && t >= this.nastaBesok && this.lager.length > 1) {
      this.besokNr++;
      const { typ, lager } = this.valjGlimt();
      this.besok = { lager, start: t, stanna: LB.kameran.stanna_sek * 1000, typ, glimt: null };
    }
    const b = this.besok;
    if (b) {
      // Det översta lagret syns utan att kameran rör sig.
      const ner = b.lager === 0 ? 0 : LB.kameran.ner_sek * 1000;
      const gatt = t - b.start;
      const l = this.lager[b.lager];
      mal = new THREE.Vector3(0, l.y, l.z).add(BESOK);
      malSikt = new THREE.Vector3(0, l.y, l.z).add(BESOK_SIKT);
      if (gatt >= ner && b.typ && !b.glimt) {
        // Kameran är framme: glimten börjar.
        const gl = byggGlimt(b.typ, { y: l.y, z: l.z, avsats: AVSATS, bredd: BRED, ljus: this.glimtljus }, this.slump);
        if (gl) {
          b.glimt = gl;
          b.stanna = Math.max(b.stanna, gl.langd);
          gl.grupp.userData.start = t;
          gl.grupp.userData.ljud = false;
          this.scene.add(gl.grupp);
        } else b.typ = null;
      }
      if (b.glimt) {
        const gl = b.glimt;
        const p = Math.min(1, (t - gl.grupp.userData.start) / gl.langd);
        gl.uppdatera(p, t);
        skak = gl.skak;
        if (!gl.grupp.userData.ljud && p >= gl.ljudVid) {
          gl.grupp.userData.ljud = true;
          // Längre ner hörs det svagare.
          if (b.typ?.ljud) this.ljud?.(b.typ.ljud, Math.max(0.3, 1 - b.lager * 0.12));
        }
      }
      if (ner === 0) f = 0;
      else if (gatt < ner) f = mjuk(gatt / ner);
      else if (gatt < ner + b.stanna) f = 1;
      else if (gatt < 2 * ner + b.stanna) f = mjuk(1 - (gatt - ner - b.stanna) / ner);
      if (gatt >= 2 * ner + b.stanna) {
        this.slutaBesok();
        const [a, c] = LB.glimtar.mellan_sek;
        this.nastaBesok = t + (a + this.slump() * (c - a)) * 1000;
      }
    }
    const pos = vila.clone().lerp(mal, f);
    const sikt = SIKT.clone().lerp(malSikt, f);
    if (skak) {
      pos.x += Math.sin(t / 23) * skak;
      pos.y += Math.sin(t / 31 + 1) * skak;
    }
    this.kamera.position.copy(pos);
    this.kamera.lookAt(sikt);
    return skak;
  }

  // skarp ritar scenen i full upplösning en gång, när de första
  // bildrutorna har gått fort nog (data/lobbyn.json, skarpa).
  private skarpProvad = false;
  private skarp() {
    const s = LB.skarpa;
    if (this.skarpProvad || this.tider.length < s.rutor) return;
    this.skarpProvad = true;
    const t = [...this.tider].sort((a, b) => a - b);
    const full = Math.min(s.bildpunkter[1], window.devicePixelRatio || 1);
    if (t[t.length >> 1] < s.ms && full > this.renderer.getPixelRatio()) {
      this.renderer.setPixelRatio(full); // storleken sätts om i rita
    }
  }

  private rita(t: number) {
    if (!this.syns || document.hidden) {
      this.igang = false;
      return;
    }
    if (this.forra) {
      this.tider.push(t - this.forra);
      if (this.tider.length > 120) this.tider.shift();
      this.skarp();
    }
    this.forra = t;
    const w = this.yta.clientWidth, h = this.yta.clientHeight;
    if (w && h && (this.canvas.width !== Math.round(w * this.renderer.getPixelRatio()) || this.canvas.height !== Math.round(h * this.renderer.getPixelRatio()))) {
      this.renderer.setSize(w, h, false);
      this.kamera.aspect = w / h;
      // På en bred skärm står lobbyn till höger, så scenen skjuts åt
      // vänster för att vandraren ska stå fri bredvid den.
      // Mellan 800 och 1100 punkter står lobbyn i nedre halvan, så scenen
      // skjuts uppåt.
      if (w >= BREDSKARM) this.kamera.setViewOffset(w, h, w * 0.2, 0, w, h);
      else if (w >= 800) this.kamera.setViewOffset(w, h, 0, h * 0.24, w, h);
      else this.kamera.clearViewOffset();
      this.kamera.updateProjectionMatrix();
    }
    const s = t / 1000;
    this.kameran(t);

    // Nedgången: vandraren går ner i mörkret.
    let ner = 0;
    if (this.ner) {
      ner = Math.min(1, (t - this.ner.start) / this.ner.ms);
      if (ner >= 1) {
        const klar = this.ner.klar;
        this.ner = null;
        klar();
      }
    }
    const f = this.vandraren;
    const z = PLATS.z - ner * 6;
    f.grupp.position.set(PLATS.x, this.hojdVid(z), z);
    f.figur.steg(t, ner > 0);
    // Medan hen väntar: höjer facklan mot trappan ibland, vänder huvudet
    // och flyttar vikten. Långsamma vågor, så att det inte upprepar sig.
    const hoj = ner > 0 ? 0 : Math.max(0, Math.sin(s * 0.21) * 1.4 - 0.4);
    f.facklan.position.set(0.34, 0.75 + hoj * 0.22, 0.12 + hoj * 0.18);
    f.figur.grupp.rotation.y = ner > 0 ? 0 : Math.sin(s * 0.17 + 1) * 0.35 * Math.max(0, Math.sin(s * 0.05));
    f.figur.grupp.rotation.z = ner > 0 ? 0 : Math.sin(s * 0.31) * 0.025;
    const fladder = 0.85 + 0.1 * Math.sin(t / 90) + 0.05 * Math.sin(t / 37);
    f.laga.scale.setScalar(0.42 * fladder);
    f.ljus.intensity = L.fackla_styrka * fladder;
    // Lagren närmast kameran lånar ljusen, och väggfacklorna fladdrar.
    const kam = this.kamera.position;
    const nara = this.lager.map((l, i) => ({ l, i, a: l.ljusVid.distanceToSquared(kam) })).sort((a, b) => a.a - b.a);
    this.lagerljus.forEach((ljus, j) => {
      const n = nara[j];
      if (!n) {
        ljus.intensity = 0;
        return;
      }
      const def = LJUS[n.l.tema] ?? LJUS.salarna;
      const fl = def.fackla ? 0.85 + 0.1 * Math.sin(t / 83 + n.i * 1.7) + 0.05 * Math.sin(t / 41 + n.i) : 1;
      ljus.position.copy(n.l.ljusVid);
      ljus.color.set(def.farg);
      ljus.intensity = def.styrka * fl;
    });
    this.lager.forEach((l, i) => l.laga?.scale.setScalar(0.4 * (0.85 + 0.1 * Math.sin(t / 83 + i * 1.7) + 0.05 * Math.sin(t / 41 + i))));
    // Namnet under figuren.
    const p = f.grupp.position.clone().add(new THREE.Vector3(0, -0.05, 0.3)).project(this.kamera);
    this.skylt.style.left = ((p.x + 1) / 2) * w + "px";
    this.skylt.style.top = ((1 - p.y) / 2) * h + "px";
    this.skylt.style.opacity = String(this.besok && this.besok.lager > 0 ? 0 : 1 - ner);
    // Dammet stiger sakta och börjar om.
    const pos = this.damm.geometry.getAttribute("position") as THREE.BufferAttribute;
    for (let j = 0; j < pos.count; j++) {
      let y = pos.getY(j) + 0.0016;
      if (y > 1.6) y = -1.4;
      pos.setY(j, y);
    }
    pos.needsUpdate = true;
    this.renderer.render(this.scene, this.kamera);
    requestAnimationFrame((tt) => this.rita(tt));
  }
}
