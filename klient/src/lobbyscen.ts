// Lobbyn som trappans topp (docs/lobbyn.md): de två vandrarna står överst i
// trappan ner i djupet, i sin klass och sin färg, var och en med en fackla
// som säger läget: tänd för den som är redo, osande för den som väntar och
// släckt för den som är borta. Nedanför trappan är det mörkt, med damm i
// luften och en svag dager uppifrån bakom dem. När ni går ner går de ner
// för trappan. Scenen ritas bara medan den syns. Färgerna och ljuset står
// i data/kartan.json (lobbyn).
import * as THREE from "three";
import kartan from "../../data/kartan.json";
import { murverk, sken, stengolv } from "./grund/stil";
import { platsfarg } from "./farger";
import * as M from "./modeller";

const K = kartan.kartan;
const L = K.lobbyn;

// Facklans läge vid en vandrare.
export type Facklelage = "tand" | "osar" | "slocknad";

// Lobbyplats är det scenen behöver veta om en vandrare.
export type Lobbyplats = { nr: number; namn: string; klass: string; lage: Facklelage };

type Figur = {
  nr: number;
  klass: string;
  lage: Facklelage;
  grupp: THREE.Group;
  figur: M.Figur;
  laga: THREE.Sprite;
  ljus: THREE.PointLight;
  rok: THREE.Sprite;
  skylt: HTMLDivElement;
};

// Var de två står, och vart de vänder sig: mot trappan.
const PLATSER = [new THREE.Vector3(-0.75, 0, 0.1), new THREE.Vector3(0.75, 0, 0.1)];
const STEG = 12; // trappsteg ner i mörkret
const STEG_DJUP = 0.34;
const STEG_HOJD = 0.2;
const BRED = 1100; // från den bredden står lobbyn till höger om scenen (stil.css)

export class Lobbyscen {
  readonly yta: HTMLDivElement;
  private canvas = document.createElement("canvas");
  private skyltar = document.createElement("div");
  private renderer: THREE.WebGLRenderer;
  private scene = new THREE.Scene();
  private kamera = new THREE.PerspectiveCamera(42, 1, 0.1, 40);
  private figurer = new Map<number, Figur>();
  private damm: THREE.Points;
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
    this.renderer.setPixelRatio(Math.min(2, window.devicePixelRatio || 1));
    const mork = new THREE.Color(L.mork);
    this.scene.background = mork;
    this.scene.fog = new THREE.Fog(mork, L.dimma[0], L.dimma[1]);
    this.bygg();
    this.damm = this.byggDamm();
    this.scene.add(this.damm);
    document.addEventListener("visibilitychange", () => this.starta());
  }

  // --- Scenen ---------------------------------------------------------

  private bygg() {
    const sten = new THREE.MeshLambertMaterial({ color: K.farger.teman.salarna.golv, map: stengolv() });
    const mur = new THREE.MeshLambertMaterial({ color: K.farger.teman.salarna.mur, map: murverk() });
    const lada = (w: number, h: number, d: number, m: THREE.Material, x: number, y: number, z: number, upprepa = 1) => {
      const g = new THREE.BoxGeometry(w, h, d);
      const uv = g.getAttribute("uv") as THREE.BufferAttribute;
      for (let i = 0; i < uv.count; i++) uv.setXY(i, uv.getX(i) * Math.max(w, d) * upprepa, uv.getY(i) * h * upprepa);
      const mesh = new THREE.Mesh(g, m);
      mesh.position.set(x, y, z);
      this.scene.add(mesh);
      return mesh;
    };
    // Avsatsen överst, och muren bakom.
    lada(5, 0.4, 3, sten, 0, -0.2, -0.6);
    lada(5, 2.6, 0.4, mur, 0, 1.1, -2.3, 0.6);
    lada(0.5, 2.6, 3, mur, -2.5, 1.1, -0.6, 0.6);
    lada(0.5, 2.6, 3, mur, 2.5, 1.1, -0.6, 0.6);
    // Trappan ner, och murarna längs den.
    for (let i = 0; i < STEG; i++) {
      const y = -(i + 1) * STEG_HOJD;
      lada(2.6, 0.4, STEG_DJUP, sten, 0, y - 0.2, 0.9 + STEG_DJUP / 2 + i * STEG_DJUP);
    }
    const langd = STEG * STEG_DJUP + 1;
    // Murarna längs trappan når bara strax över avsatsen, så att de inte
    // skymmer vandrarna.
    lada(0.5, 3, langd, mur, -1.55, -1.1, 0.9 + langd / 2, 0.6);
    lada(0.5, 3, langd, mur, 1.55, -1.1, 0.9 + langd / 2, 0.6);
    // En svag, kall dager uppifrån bakom dem, och nästan inget annat.
    const dager = new THREE.DirectionalLight(L.dager, L.dager_styrka);
    dager.position.set(-1, 5, -5);
    this.scene.add(dager, new THREE.HemisphereLight(L.dager, L.mork, 0.25));
  }

  // byggDamm är dammet som svävar sakta i luften över trappan.
  private byggDamm(): THREE.Points {
    const antal = 160;
    const p = new Float32Array(antal * 3);
    for (let i = 0; i < antal; i++) {
      p[i * 3] = (Math.random() - 0.5) * 4;
      p[i * 3 + 1] = Math.random() * 2.4 - 0.6;
      p[i * 3 + 2] = Math.random() * 4 - 1.8;
    }
    const g = new THREE.BufferGeometry();
    g.setAttribute("position", new THREE.BufferAttribute(p, 3));
    const m = new THREE.PointsMaterial({ color: 0xd8c8a8, size: 0.025, transparent: true, opacity: 0.45, depthWrite: false });
    return new THREE.Points(g, m);
  }

  // figur bygger en vandrare med sin fackla, eller bygger om den när
  // klassen har bytts.
  private figur(p: Lobbyplats, i: number): Figur {
    let f = this.figurer.get(p.nr);
    if (f && f.klass === p.klass) return f;
    if (f) {
      this.scene.remove(f.grupp);
      f.skylt.remove();
    }
    const farg = platsfarg(p.nr);
    const figur = M.miniatyr(M.vandrare(p.klass, farg), farg);
    const grupp = new THREE.Group();
    grupp.add(figur.grupp);
    const plats = PLATSER[i % PLATSER.length];
    grupp.position.copy(plats);
    grupp.rotation.y = 0; // mot trappan, +z
    // Facklan i vänster hand: ett skaft, en låga, rök och ett ljus.
    const skaft = new THREE.Mesh(new THREE.CylinderGeometry(0.03, 0.025, 0.42, 6), new THREE.MeshLambertMaterial({ color: 0x5a3e24 }));
    skaft.position.set(0.34, 0.95, 0.12);
    skaft.rotation.z = -0.25;
    const laga = new THREE.Sprite(new THREE.SpriteMaterial({ map: sken(), color: K.farger.flamma, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending }));
    laga.position.set(0.4, 1.22, 0.12);
    laga.scale.setScalar(0.42);
    const rok = new THREE.Sprite(new THREE.SpriteMaterial({ map: sken(), color: 0x8a8378, transparent: true, opacity: 0, depthWrite: false }));
    rok.position.set(0.4, 1.4, 0.12);
    rok.scale.setScalar(0.3);
    const ljus = new THREE.PointLight(0xffa64a, 0, 5, 1.6);
    ljus.position.set(0.4, 1.3, 0.3);
    grupp.add(skaft, laga, rok, ljus);
    this.scene.add(grupp);
    const skylt = document.createElement("div");
    skylt.className = "skylt";
    this.skyltar.append(skylt);
    f = { nr: p.nr, klass: p.klass, lage: p.lage, grupp, figur, laga, ljus, rok, skylt };
    this.figurer.set(p.nr, f);
    return f;
  }

  // --- Läget ----------------------------------------------------------

  // uppdatera ställer vandrarna efter lobbyn: vilka som finns, klassen och
  // facklan.
  uppdatera(platser: Lobbyplats[]) {
    const sedda = new Set<number>();
    platser.slice(0, 2).forEach((p, i) => {
      const f = this.figur(p, i);
      f.lage = p.lage;
      f.skylt.textContent = p.namn;
      f.skylt.style.color = platsfarg(p.nr);
      sedda.add(p.nr);
    });
    for (const [nr, f] of this.figurer) {
      if (sedda.has(nr)) continue;
      this.scene.remove(f.grupp);
      f.skylt.remove();
      this.figurer.delete(nr);
    }
  }

  // visa sätter på och av scenen, när lobbyn syns eller inte.
  visa(pa: boolean) {
    this.syns = pa;
    this.starta();
  }

  // gaNer låter vandrarna gå ner för trappan på ms millisekunder.
  gaNer(ms: number): Promise<void> {
    return new Promise((klar) => {
      this.ner = { start: performance.now(), ms, klar };
      this.syns = true;
      this.starta();
    });
  }

  // lage är det webbläsarprovet läser: vandrarna och hur lång tid en
  // bildruta tar (median, i ms).
  lage() {
    const t = [...this.tider].sort((a, b) => a - b);
    return {
      figurer: [...this.figurer.values()].map((f) => ({ nr: f.nr, klass: f.klass, lage: f.lage })),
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

  private rita(t: number) {
    if (!this.syns || document.hidden) {
      this.igang = false;
      return;
    }
    if (this.forra) {
      this.tider.push(t - this.forra);
      if (this.tider.length > 120) this.tider.shift();
    }
    this.forra = t;
    const w = this.yta.clientWidth, h = this.yta.clientHeight;
    if (w && h && (this.canvas.width !== Math.round(w * this.renderer.getPixelRatio()) || this.canvas.height !== Math.round(h * this.renderer.getPixelRatio()))) {
      this.renderer.setSize(w, h, false);
      this.kamera.aspect = w / h;
      // På en bred skärm står lobbyn till höger, så scenen skjuts åt
      // vänster för att vandrarna ska stå fria bredvid den.
      if (w >= BRED) this.kamera.setViewOffset(w, h, w * 0.2, 0, w, h);
      else this.kamera.clearViewOffset();
      this.kamera.updateProjectionMatrix();
    }
    // Kameran står snett nedanför i trappan och tittar upp mot dem, och
    // rör sig sakta. Siktpunkten ligger lågt, så att vandrarna står i
    // bildens övre del, ovanför lobbyn.
    const s = t / 1000;
    this.kamera.position.set(2.1 + Math.sin(s * 0.13) * 0.2, 3.3 + Math.sin(s * 0.09) * 0.06, 6.8);
    this.kamera.lookAt(0, -0.6, 0.3);

    // Nedgången: de vänder sig mot trappan och går ner i mörkret.
    let ner = 0;
    if (this.ner) {
      ner = Math.min(1, (t - this.ner.start) / this.ner.ms);
      if (ner >= 1) {
        const klar = this.ner.klar;
        this.ner = null;
        klar();
      }
    }
    let i = 0;
    for (const f of this.figurer.values()) {
      const plats = PLATSER[i++ % PLATSER.length];
      const steg = ner * 7;
      f.grupp.position.set(plats.x * (1 - ner * 0.5), -Math.max(0, steg - 1) * STEG_HOJD, plats.z + steg * STEG_DJUP);
      f.figur.steg(t, ner > 0);
      // Facklan: tänd, osande eller släckt.
      const fladder = 0.85 + 0.1 * Math.sin(t / 90 + f.nr) + 0.05 * Math.sin(t / 37 + f.nr * 2);
      const tand = f.lage === "tand", osar = f.lage === "osar";
      f.laga.visible = tand || osar;
      f.laga.scale.setScalar(tand ? 0.42 * fladder : 0.12);
      f.ljus.intensity = tand ? L.fackla_styrka * fladder : osar ? L.fackla_styrka * 0.08 : 0;
      const rokFas = (t / 2400 + f.nr * 0.5) % 1;
      (f.rok.material as THREE.SpriteMaterial).opacity = osar ? 0.35 * (1 - rokFas) : 0;
      f.rok.position.y = 1.3 + rokFas * 0.6;
      // Namnet under figuren.
      const p = f.grupp.position.clone().add(new THREE.Vector3(0, -0.12, 0.4)).project(this.kamera);
      f.skylt.style.left = ((p.x + 1) / 2) * w + "px";
      f.skylt.style.top = ((1 - p.y) / 2) * h + "px";
      f.skylt.style.opacity = String(1 - ner);
    }
    // Dammet stiger sakta och börjar om.
    const pos = this.damm.geometry.getAttribute("position") as THREE.BufferAttribute;
    for (let j = 0; j < pos.count; j++) {
      let y = pos.getY(j) + 0.0016;
      if (y > 1.9) y = -0.6;
      pos.setY(j, y);
    }
    pos.needsUpdate = true;
    this.renderer.render(this.scene, this.kamera);
    requestAnimationFrame((tt) => this.rita(tt));
  }
}
