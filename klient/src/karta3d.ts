// Kartan snett ovanifrån (docs/kartan.md), i three.js. En ruta är en enhet
// i världen, x åt höger och y som z. Kameran tittar längs diagonalen och
// vrids aldrig, så norr pekar uppåt åt höger.
//
// Varje chunk byggs till en form per material: golvet, murarnas sidor och
// toppar, och berget bakom murarna. Bara murrutor som gränsar till golv får
// sidor. Chunkarna byggs när kameran närmar sig, högst en per bildruta, och
// släpps när den har gått.
//
// Ljuset: en ljusbild med en pixel per ruta för området runt kameran, med
// hur mycket facklornas sken når dit, som golvet och murarna läser. De
// facklor som står närmast mitten lyser dessutom som riktiga ljus, och var
// vandrare bär en egen fackla.
//
// Sikten (docs/sikten.md): en siktbild över samma område, med det man ser
// nu och det man har sett. Det man ser ritas i ljuset, minnet mörkt och
// avfärgat, och det okända kastas bort så att bakgrunden syns. Den förra
// och den nya siktbilden blandas en stund, så att kanten tonar mjukt.
import * as THREE from "three";
import { mergeGeometries } from "three/examples/jsm/utils/BufferGeometryUtils.js";
import kartan from "../../data/kartan.json";
import sparen from "../../data/sparen.json";
import { FRAN, Kamera } from "./grund/kamera";
import { jord, konturer, kullersten, murverk, sken, skugga, stengolv } from "./grund/stil";
import { dekorDelar, uppgangFigur } from "./dekor";
import { platsfarg } from "./farger";
import * as M from "./modeller";
import type { Chunkvy, Kartlage, Kartvy, Vandrarvy } from "./platt";

// TONA är hur länge den förra och den nya siktbilden blandas, i ms.
const TONA = 220;

const K = kartan.kartan;
// Fotspårens genomskinlighet efter ålder, från de färska till de nästan
// bortblekta.
const SPAR_OPACITET = [0.85, 0.62, 0.4, 0.2];
const H = K.murhojd;

// golv är sant för en ruta man kan stå på, också grunt vatten.
const golv = (t: string) => t === "." || t === "<" || t === "~";
// TRYCK_TILLBAKA är hur många rutor ett tryck på en mur går tillbaka mot
// kameran för att hitta golvet framför den.
const TRYCK_TILLBAKA = 4;
// oppen är sant för en ruta som inte är mur eller berg: golv, djupt vatten,
// klyftor och de stängda portarna, som står på golvet.
const oppen = (t: string) => golv(t) || t === "w" || t === "_" || t === "%" || t === "=" || t === "+";
// KLYFTA är hur djupt klyftornas kanter går ner.
const KLYFTA = 1.6;

// Hållen en fackla vetter åt (djupet.go).
const SODER = 0;
const OSTER = 1;

// Temana och dekorens färger (data/kartan.json, docs/miljoerna.md).
const TEMAN = K.farger.teman as Record<string, Record<string, string>>;
const FORSTA_TEMAT = Object.keys(TEMAN)[0];
const DEKOR = K.farger.dekor as Record<string, string[]>;
// Skenets färg för det som lyser (docs/miljoerna-b.md), och facklornas.
const SKEN = K.farger.sken as Record<string, string>;
// Vägarnas upp färger (docs/natten.md).
const UPPGANG = K.farger.uppgang;
const FACKELFARG = new THREE.Color(0xffa64a);
// skenPlats är var skenet från en lysande sak på muren (x, z) sitter:
// framför muren, mot golvet, som den höga dekoren står.
function skenPlats(x: number, z: number, hall: number, hog = true): THREE.Vector3 {
  if (!hog) return new THREE.Vector3(x + 0.5, 0.6, z + 0.5);
  return hall === SODER ? new THREE.Vector3(x + 0.5, 0.45, z + 1.15) : new THREE.Vector3(x + 1.15, 0.45, z + 0.5);
}

// golvMonster och murMonster ger texturen för temats golv och murar.
function golvMonster(m: string): THREE.Texture {
  if (m === "kullersten") return kullersten();
  if (m === "jord") return jord();
  return stengolv();
}
function murMonster(m: string): THREE.Texture {
  return m === "berg" ? stengolv() : murverk();
}
type Del = "golv" | "mur" | "murtopp" | "berg";

// En byggd chunk: formerna och det som står i den.
type Byggd = {
  grupp: THREE.Group;
  facklor: { p: THREE.Vector3; x: number; y: number; grupp: THREE.Group }[];
  synliga: { x: number; y: number; o: THREE.Object3D }[]; // det som bara syns där man har sett
  kanTas: string[]; // "x,y" för det som kan tas eller öppnas: chunken byggs om när det har tagits
  sken: { p: THREE.Vector3; x: number; y: number; farg: THREE.Color; radie: number }[]; // det som lyser
};

// Siktbilden i shadern: den förra och den nya blandas, och det man aldrig
// har sett kastas bort. Läget flyttas en aning in från ytan, så att en murs
// sida läser rutan den hör till.
const SIKT_HUVUD = `uniform sampler2D uLjus;
uniform sampler2D uSikt;
uniform sampler2D uSiktForra;
uniform float uBlanda;
uniform vec2 uUrsprung;
uniform vec2 uStorlek;
vec2 siktPunkt() {
  vec2 p = (vVarld.xz - vNormV.xz * 0.05 - uUrsprung) / uStorlek;
  return p;
}
vec2 sikten() {
  vec2 p = siktPunkt();
  if (p.x < 0.0 || p.y < 0.0 || p.x > 1.0 || p.y > 1.0) return vec2(0.0);
  return mix(texture2D(uSiktForra, p).rg, texture2D(uSikt, p).rg, uBlanda);
}`;

// siktKod lägger sikten på färgen: det man ser som det är, minnet mörkt
// och avfärgat, och det okända bort. ljus är sant för ett material som har
// ljus att ta bort i minnet.
function siktKod(ljus: boolean): string {
  return `{
    vec2 sk = sikten();
    if (sk.g < 0.04) discard;
    float lum = dot(${ljus ? "diffuseColor.rgb" : "outgoingLight"}, vec3(0.3, 0.59, 0.11));
    vec3 minnet = vec3(lum) * vec3(0.5, 0.56, 0.7) * ${ljus ? "0.3" : "1.0"} * sk.g;
    outgoingLight = mix(minnet, outgoingLight, sk.r);
  }`;
}

// Byggare samlar fyrhörningar till en form.
class Byggare {
  p: number[] = [];
  n: number[] = [];
  i: number[] = [];

  // fyr lägger en fyrhörning med normalen nx, ny, nz. Hörnen kommer i
  // ordning runt kanten; vänds de fel vänds de rätt.
  fyr(h: number[][], nx: number, ny: number, nz: number) {
    const [a, b, c] = h;
    const ux = b[0] - a[0], uy = b[1] - a[1], uz = b[2] - a[2];
    const vx = c[0] - a[0], vy = c[1] - a[1], vz = c[2] - a[2];
    const dot = (uy * vz - uz * vy) * nx + (uz * vx - ux * vz) * ny + (ux * vy - uy * vx) * nz;
    const hörn = dot < 0 ? [h[0], h[3], h[2], h[1]] : h;
    const bas = this.p.length / 3;
    for (const q of hörn) {
      this.p.push(q[0], q[1], q[2]);
      this.n.push(nx, ny, nz);
    }
    this.i.push(bas, bas + 1, bas + 2, bas, bas + 2, bas + 3);
  }

  geometri(): THREE.BufferGeometry | null {
    if (!this.i.length) return null;
    const g = new THREE.BufferGeometry();
    g.setAttribute("position", new THREE.Float32BufferAttribute(this.p, 3));
    g.setAttribute("normal", new THREE.Float32BufferAttribute(this.n, 3));
    g.setIndex(this.i);
    return g;
  }
}

// En figur på kartan: modellen och var den var.
type Aktor = { figur: M.Figur; skylt: HTMLDivElement; vinkel: number; forra: THREE.Vector3 | null; klass: string };

export class Karta3d implements Kartvy {
  private renderer: THREE.WebGLRenderer;
  private scene = new THREE.Scene();
  private kamera: Kamera;
  private yta: HTMLElement;
  private canvas: HTMLCanvasElement;
  private skyltar: HTMLDivElement;
  private lage: Kartlage | null = null;
  private mottagen = 0;
  private data = new Map<string, Chunkvy>(); // "cx,cy" → chunken
  private byggda = new Map<string, Byggd>();
  private aktorer = new Map<number, Aktor>();
  // Irrblossen, ett för varje död vars låga brinner (vackelsen.go).
  private irrbloss = new Map<number, THREE.Group>();
  private igang = false;
  private forraBild = 0;
  private niva: number; // index i nivaer
  private smal = matchMedia("(max-width: 700px)");

  // Ljuset.
  private man = new THREE.HemisphereLight(0x9aa6c8, 0x14121a, K.manljus);
  private sol = new THREE.DirectionalLight(0xb8c4e0, K.manljus * 0.7);
  private ljus: THREE.PointLight[] = [];
  private egnaFacklor: THREE.PointLight[] = [];
  private ljusbild = {
    uLjus: { value: new THREE.DataTexture(new Uint8Array(4), 1, 1) },
    uUrsprung: { value: new THREE.Vector2() },
    uStorlek: { value: new THREE.Vector2(1, 1) },
    uSikt: { value: new THREE.DataTexture(new Uint8Array(4), 1, 1) },
    uSiktForra: { value: new THREE.DataTexture(new Uint8Array(4), 1, 1) },
    uBlanda: { value: 1 },
  };
  private ljusNyckel = "";
  private siktNyckel = "";
  private siktTid = 0; // när den nya siktbilden kom
  private siktCentrum = ""; // chunken mitt i siktbilden
  private bortaAntal = 0;
  private skenGrupp = new THREE.Group(); // skenet från den andras fackla på avstånd
  private varelser = new Map<number, { figur: M.Figur; vinkel: number; forra: THREE.Vector3 | null; dog: number | null }>();
  private hogGrupp = new THREE.Group(); // guld och packningar på golvet
  private fallGrupp = new THREE.Group(); // fällorna man känner till
  private fallNyckel = "";
  private hogNyckel = "";
  // Den andras fotspår: en form per ålder, så att de äldre är blekare.
  private sparFormer: THREE.InstancedMesh[] = [];
  private sparNyckel = "";
  // Facklorna vandrarna har satt upp, och de tända som lyser.
  private uppsattGrupp = new THREE.Group();
  private uppsattNyckel = "";
  private uppsattaLjus: { p: THREE.Vector3; x: number; y: number; hall: number }[] = [];
  // Eldstäderna som brinner (nara.go): lågorna, och deras ljus.
  private eldGrupp = new THREE.Group();
  private eldNyckel = "";
  private eldLjus: { p: THREE.Vector3; x: number; y: number }[] = [];
  // De ristade tecknen, och texten för det närmaste.
  private teckenGrupp = new THREE.Group();
  private teckenNyckel = "";
  private teckenSkylt: HTMLDivElement | null = null;
  private teckenStalle: THREE.Vector3 | null = null;
  private material = new Map<string, THREE.Material>();
  private flamma = new THREE.MeshBasicMaterial({ color: K.farger.flamma });
  private skenMaterial = new THREE.SpriteMaterial({ map: sken(), color: K.farger.flamma, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending });

  // Tidsmätningen, för att gå lättare när det går trögt.
  private rutor: number[] = [];
  private lag = false;

  constructor(
    yta: HTMLElement,
    private vidTryck: (x: number, y: number) => void,
    private vidNiva: (namn: string) => void,
  ) {
    this.yta = yta;
    this.canvas = document.createElement("canvas");
    this.canvas.className = "karta3d";
    yta.prepend(this.canvas);
    this.skyltar = document.createElement("div");
    this.skyltar.className = "skyltar";
    yta.append(this.skyltar);
    this.renderer = new THREE.WebGLRenderer({ canvas: this.canvas, antialias: true });
    this.renderer.setPixelRatio(Math.min(2, window.devicePixelRatio || 1));
    this.renderer.shadowMap.enabled = true;
    this.renderer.shadowMap.type = THREE.PCFShadowMap;
    this.scene.background = new THREE.Color(K.farger.bakgrund);

    this.kamera = new Kamera(this.canvas);
    this.kamera.dragning = false;
    this.kamera.granser(1.5, 80);
    // Ett tryck på en mur träffar golvet bakom den, sett från kameran.
    // Den som trycker på en mur menar golvet framför den, så trycket går
    // tillbaka mot kameran till den första golvruta det kommer till.
    this.kamera.vidTryck = (p) => {
      const mot = new THREE.Vector2(FRAN.x, FRAN.z).normalize();
      for (let d = 0; d <= TRYCK_TILLBAKA; d += 0.25) {
        const x = Math.floor(p.x + mot.x * d), y = Math.floor(p.z + mot.y * d);
        if (golv(this.ruta(x, y))) {
          this.vidTryck(x, y);
          return;
        }
      }
    };
    this.kamera.vidZoom = () => this.vidNiva(""); // hjulet och fingrarna: mellan nivåerna

    this.sol.castShadow = true;
    this.sol.shadow.mapSize.set(1024, 1024);
    this.scene.add(this.man, this.sol, this.sol.target, this.skenGrupp, this.hogGrupp, this.fallGrupp, this.uppsattGrupp, this.eldGrupp, this.teckenGrupp);
    // Fotspåren: två avlånga avtryck, som pekar mot −z innan de vrids.
    const fot = (x: number, z: number) => {
      const g = new THREE.CircleGeometry(0.075, 8);
      g.scale(1, 1.7, 1);
      g.rotateX(-Math.PI / 2);
      g.translate(x, 0, z);
      return g;
    };
    const fotter = mergeGeometries([fot(-0.1, 0.13), fot(0.1, -0.15)]);
    for (const opacitet of SPAR_OPACITET) {
      const m = new THREE.InstancedMesh(fotter, new THREE.MeshBasicMaterial({ transparent: true, opacity: opacitet, depthWrite: false, polygonOffset: true, polygonOffsetFactor: -2 }), 512);
      m.count = 0;
      m.frustumCulled = false;
      this.sparFormer.push(m);
      this.scene.add(m);
    }
    const antal = this.smal.matches ? Math.ceil(K.ljuskallor / 2) : K.ljuskallor;
    for (let i = 0; i < antal; i++) {
      const l = new THREE.PointLight(0xffa64a, 0, K.fackla_radie, 1.6);
      this.ljus.push(l);
      this.scene.add(l);
    }
    for (let i = 0; i < 2; i++) {
      const l = new THREE.PointLight(0xffb560, 0, K.vandrarens_fackla.radie, 1.4);
      this.egnaFacklor.push(l);
      this.scene.add(l);
    }

    this.niva = this.lasNiva();
    new ResizeObserver(() => this.anpassa()).observe(yta);
    this.anpassa();
  }

  // --- Nivåerna -----------------------------------------------------

  private nivaer() {
    return K.nivaer.filter((n) => this.smal.matches || !("bara_smal" in n && n.bara_smal));
  }

  private lasNiva(): number {
    const nv = this.nivaer();
    try {
      const sparad = localStorage.getItem("djupet-zoom");
      const i = nv.findIndex((n) => n.namn === sparad);
      if (i >= 0) return i;
    } catch {
      // ingen lagring
    }
    return this.smal.matches ? 0 : Math.max(0, nv.findIndex((n) => n.namn === K.forval));
  }

  // byt går närmare (d < 0) eller längre ut (d > 0), eller runt (d = 0).
  byt(d: number) {
    const nv = this.nivaer();
    this.niva = d === 0 ? (this.niva + 1) % nv.length : Math.max(0, Math.min(nv.length - 1, this.niva + d));
    try {
      localStorage.setItem("djupet-zoom", nv[this.niva].namn);
    } catch {
      // ingen lagring
    }
    this.kamera.zoomaTill(this.halvFor(nv[this.niva].rutor), K.zoom_ms);
    this.vidNiva(nv[this.niva].namn);
  }

  // kan säger om det finns en nivå närmare (d < 0) eller längre ut (d > 0).
  kan(d: number): boolean {
    const i = this.niva + d;
    return i >= 0 && i < this.nivaer().length;
  }

  nivaNamn(): string {
    return this.nivaer()[this.niva].namn;
  }

  // halvFor ger kamerans halva höjd när så många rutor syns tvärs över den
  // smalaste ledden. En ruta är √2 bred på skärmen och knappt tre fjärdedelar
  // hög, eftersom kameran tittar snett.
  private halvFor(rutor: number): number {
    const asp = this.canvas.clientWidth / Math.max(1, this.canvas.clientHeight);
    return Math.max((rutor * 0.74) / 2, (rutor * Math.SQRT2) / (2 * asp));
  }

  private anpassa() {
    const w = this.yta.clientWidth, h = this.yta.clientHeight;
    if (!w || !h) return;
    this.renderer.setSize(w, h, false);
    this.kamera.storlek(w, h);
    this.kamera.zoomaTill(this.vanligHalv(), 0);
  }

  // vanligHalv är halva höjden för den nivå kameran står på.
  private vanligHalv(): number {
    return this.halvFor(this.nivaer()[Math.min(this.niva, this.nivaer().length - 1)].rutor);
  }

  // Nedstigningen (docs/stamningen.md): kameran börjar högt ovanför och
  // sjunker ner till nivån den står på, och den egna facklan tänds sist.
  private nedstiger: { start: number; ms: number } | null = null;

  nedstigning(ms: number) {
    this.nedstiger = { start: performance.now(), ms };
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    this.kamera.zoomaTill(this.halvFor(70), 0);
    this.kamera.zoomaTill(this.vanligHalv(), ms * 0.9);
  }

  // hoppaOver avslutar nedstigningen direkt.
  hoppaOver() {
    if (!this.nedstiger) return;
    this.nedstiger = null;
    this.kamera.zoomaTill(this.vanligHalv(), 250);
  }

  // facklanTands är hur mycket av den egna facklan som har tänts under
  // nedstigningen, 0–1: den tänds under den sista tredjedelen.
  private facklanTands(): number {
    const n = this.nedstiger;
    if (!n) return 1;
    const f = (performance.now() - n.start) / n.ms;
    if (f >= 1) {
      this.nedstiger = null;
      return 1;
    }
    return Math.max(0, Math.min(1, (f - 0.6) / 0.4));
  }

  // --- Kartvy --------------------------------------------------------

  nyaChunks(chunks: Chunkvy[]) {
    for (const c of chunks) {
      const k = c.cx + "," + c.cy;
      this.data.set(k, c);
      // Grannarna kan behöva murar mot den nya chunken.
      for (const [dx, dy] of [[1, 0], [-1, 0], [0, 1], [0, -1], [0, 0]]) this.slapp((c.cx + dx) + "," + (c.cy + dy));
    }
    this.ljusNyckel = "";
  }

  // provaSkugga bygger ett MeshBasicMaterial med skuggningens krok och
  // kompilerar det, så att webbläsarprovet ser om shadern går att bygga
  // (docs/losa-tradar-2.md). Ett fel kommer i konsolen.
  provaSkugga(): boolean {
    const m = new THREE.MeshBasicMaterial({ color: 0x808080 });
    skugga(m, { nyckel: "prov" });
    const mesh = new THREE.Mesh(new THREE.BoxGeometry(1, 1, 1), m);
    const scen = new THREE.Scene();
    scen.add(mesh);
    this.renderer.compile(scen, this.kamera.cam);
    m.dispose();
    mesh.geometry.dispose();
    return true;
  }

  // visaSchaktet ställer ljusschaktet efter dånet (docs/natten.md): en
  // bred pelare av dagsljus som syns på långt håll, också genom det okända.
  private schaktet: THREE.Group | null = null;
  private schaktVid = "";
  private visaSchaktet(p: [number, number] | undefined) {
    const k = p ? p.join(",") : "";
    if (k === this.schaktVid) return;
    this.schaktVid = k;
    if (this.schaktet) this.scene.remove(this.schaktet);
    this.schaktet = null;
    if (!p) return;
    const g = new THREE.Group();
    g.position.set(p[0] + 0.5, 0, p[1] + 0.5);
    for (const [r0, r1, ljus] of [[0.5, 0.8, 0.22], [0.9, 1.4, 0.1]]) {
      const pelare = new THREE.Mesh(
        new THREE.CylinderGeometry(r0, r1, 12, 20, 1, true),
        new THREE.MeshBasicMaterial({ color: UPPGANG.ljus, transparent: true, opacity: ljus, depthWrite: false, blending: THREE.AdditiveBlending, side: THREE.DoubleSide }),
      );
      pelare.position.y = 6;
      g.add(pelare);
    }
    const flack = new THREE.Mesh(
      new THREE.CircleGeometry(0.9, 20).rotateX(-Math.PI / 2),
      new THREE.MeshBasicMaterial({ color: UPPGANG.ljus, transparent: true, opacity: 0.35, depthWrite: false, blending: THREE.AdditiveBlending }),
    );
    flack.position.y = 0.02;
    g.add(flack);
    this.scene.add(g);
    this.schaktet = g;
  }

  glom() {
    this.visaSchaktet(undefined);
    for (const k of [...this.byggda.keys()]) this.slapp(k);
    this.data.clear();
    this.ljusNyckel = "";
  }

  uppdatera(lage: Kartlage) {
    this.lage = lage;
    this.mottagen = performance.now();
    this.visaSchaktet(lage.natt?.schakt);
    if (!this.igang) {
      this.igang = true;
      this.forraBild = 0;
      requestAnimationFrame((t) => this.bild(t));
    }
  }

  stanna() {
    this.igang = false;
    this.lage = null;
    for (const a of this.aktorer.values()) {
      this.scene.remove(a.figur.grupp);
      a.skylt.remove();
    }
    this.aktorer.clear();
  }

  // narmasteFackla ger rutan framför den väggfackla närmast (x, y) som man
  // har sett och som sitter kvar (för webbläsarprovet).
  narmasteFackla(x: number, y: number): [number, number] | null {
    const l = this.lage;
    if (!l) return null;
    const n = l.chunkSida;
    let bast: [number, number] | null = null;
    let d = Infinity;
    for (const c of this.data.values()) {
      for (const [fx, fy, hall] of c.facklor) {
        const wx = c.cx * n + fx, wy = c.cy * n + fy;
        if (l.borta.has(wx + "," + wy) || !l.minne.harSett(wx, wy)) continue;
        const fram: [number, number] = hall === SODER ? [wx, wy + 1] : [wx + 1, wy];
        const dd = Math.abs(fram[0] - x) + Math.abs(fram[1] - y);
        if (dd < d) {
          d = dd;
          bast = fram;
        }
      }
    }
    return bast;
  }

  // skarmpunkt ger var en ruta syns på skärmen (för webbläsarprovet).
  skarmpunkt(x: number, y: number): { x: number; y: number } {
    return this.kamera.skarmpunkt(new THREE.Vector3(x + 0.5, 0, y + 0.5));
  }

  // --- Rutorna och chunkarna ----------------------------------------

  private ruta(x: number, y: number): string {
    const n = this.lage?.chunkSida ?? 32;
    const cx = Math.floor(x / n), cy = Math.floor(y / n);
    const c = this.data.get(cx + "," + cy);
    if (!c) return "";
    return c.rutor[(y - cy * n) * n + (x - cx * n)];
  }

  private mat(tema: string, del: Del): THREE.Material {
    const k = tema + del;
    let m = this.material.get(k);
    if (m) return m;
    const t = TEMAN[tema] ?? TEMAN[FORSTA_TEMAT];
    const farg = t[del];
    if (del === "berg") {
      // Berget lyser av sig självt och tar inget ljus, men har normaler som
      // sikten behöver.
      m = new THREE.MeshLambertMaterial({ color: 0x000000, emissive: farg });
      skugga(m, { uniforms: this.ljusbild, fragmentHuvud: SIKT_HUVUD, sist: siktKod(false), nyckel: "berg" });
    } else {
      const tex = del === "golv" ? golvMonster(t.golv_monster) : murMonster(t.mur_monster);
      const lm = new THREE.MeshLambertMaterial({ color: farg, map: tex });
      this.ljusbildPa(lm, del === "golv" ? 2 : 1);
      m = lm;
    }
    this.material.set(k, m);
    return m;
  }

  // ljusbildPa lägger texturen efter läget i världen och facklornas sken
  // ur ljusbilden på materialet.
  private ljusbildPa(m: THREE.Material, skala: number) {
    skugga(m, {
      varldsUv: skala,
      malad: true,
      uniforms: this.ljusbild,
      fragmentHuvud: SIKT_HUVUD,
      sist: siktKod(true),
      efterEmissive: `{
        vec2 lp = (vVarld.xz - uUrsprung) / uStorlek;
        vec3 lj = (lp.x < 0.0 || lp.y < 0.0 || lp.x > 1.0 || lp.y > 1.0) ? vec3(0.0) : texture2D(uLjus, lp).rgb;
        totalEmissiveRadiance += diffuseColor.rgb * lj * 0.55;
      }`,
      nyckel: "djup",
    });
  }

  private slapp(k: string) {
    const b = this.byggda.get(k);
    if (!b) return;
    this.scene.remove(b.grupp);
    b.grupp.traverse((o) => {
      if (o instanceof THREE.Mesh && o.userData.egen) o.geometry.dispose();
    });
    this.byggda.delete(k);
  }

  // bygg bygger chunken till former.
  private bygg(c: Chunkvy): Byggd {
    const n = this.lage!.chunkSida;
    const tema = c.tema in TEMAN ? c.tema : FORSTA_TEMAT;
    const ox = c.cx * n, oz = c.cy * n;
    const b: Record<Del, Byggare> = { golv: new Byggare(), mur: new Byggare(), murtopp: new Byggare(), berg: new Byggare() };
    // Vattnet ligger som en yta strax över golvet (docs/miljoerna-b.md).
    const vatten = { "~": new Byggare(), w: new Byggare() };
    // Klyftorna: kanterna ner i mörkret och en svart botten.
    const klyfta = { kant: new Byggare(), botten: new Byggare() };
    const extra: THREE.BufferGeometry[] = []; // ras
    const galler: THREE.BufferGeometry[] = [];
    const tunga: THREE.BufferGeometry[] = [];
    const grupp = new THREE.Group();
    const synliga: Byggd["synliga"] = [];
    const borta = this.lage!.borta;
    for (let ly = 0; ly < n; ly++) {
      for (let lx = 0; lx < n; lx++) {
        const t = c.rutor[ly * n + lx];
        const x = ox + lx, z = oz + ly;
        if (t === "_") {
          const D = -KLYFTA;
          klyfta.botten.fyr([[x, D, z], [x + 1, D, z], [x + 1, D, z + 1], [x, D, z + 1]], 0, 1, 0);
          // En kant där grannen inte är klyfta, vänd in mot hålet.
          if (this.ruta(x - 1, z) !== "_") klyfta.kant.fyr([[x, 0, z], [x, 0, z + 1], [x, D, z + 1], [x, D, z]], 1, 0, 0);
          if (this.ruta(x + 1, z) !== "_") klyfta.kant.fyr([[x + 1, 0, z], [x + 1, 0, z + 1], [x + 1, D, z + 1], [x + 1, D, z]], -1, 0, 0);
          if (this.ruta(x, z - 1) !== "_") klyfta.kant.fyr([[x, 0, z], [x + 1, 0, z], [x + 1, D, z], [x, D, z]], 0, 0, 1);
          if (this.ruta(x, z + 1) !== "_") klyfta.kant.fyr([[x, 0, z + 1], [x + 1, 0, z + 1], [x + 1, D, z + 1], [x, D, z + 1]], 0, 0, -1);
          continue;
        }
        if (oppen(t)) {
          b.golv.fyr([[x, 0, z], [x + 1, 0, z], [x + 1, 0, z + 1], [x, 0, z + 1]], 0, 1, 0);
          if (t === "~" || t === "w") vatten[t].fyr([[x, 0.04, z], [x + 1, 0.04, z], [x + 1, 0.04, z + 1], [x, 0.04, z + 1]], 0, 1, 0);
          if (t === "%") extra.push(...ras(x, z));
          if (t === "=") galler.push(...gallret(x, z, lx === 0 || lx === n - 1));
          // Det tunga gallret (tva.go) står tvärs över öppningen i muren.
          if (t === "+") tunga.push(...tungaGallret(x, z, !oppen(this.ruta(x, z - 1)) && !oppen(this.ruta(x, z + 1))));
          if (t === "<") {
            const tr = trappa(x, z, this.lage!.vandrare.find((v) => v.ingang[0] === x && v.ingang[1] === z)?.nr ?? 0, this.mat(tema, "mur"));
            grupp.add(tr);
            synliga.push({ x, y: z, o: tr });
          }
          continue;
        }
        // Mur eller berg: en mur har golv bredvid sig.
        const grannar: [number, number, number, number][] = [[1, 0, 1, 0], [-1, 0, -1, 0], [0, 1, 0, 1], [0, -1, 0, -1]];
        const mot = grannar.filter(([dx, dy]) => oppen(this.ruta(x + dx, z + dy)));
        const nara = mot.length > 0 || [[1, 1], [1, -1], [-1, 1], [-1, -1]].some(([dx, dy]) => oppen(this.ruta(x + dx, z + dy)));
        if (!nara) {
          b.berg.fyr([[x, H, z], [x + 1, H, z], [x + 1, H, z + 1], [x, H, z + 1]], 0, 1, 0);
          continue;
        }
        b.murtopp.fyr([[x, H, z], [x + 1, H, z], [x + 1, H, z + 1], [x, H, z + 1]], 0, 1, 0);
        for (const [dx, dy] of mot) {
          if (dx === 1) b.mur.fyr([[x + 1, 0, z], [x + 1, 0, z + 1], [x + 1, H, z + 1], [x + 1, H, z]], 1, 0, 0);
          if (dx === -1) b.mur.fyr([[x, 0, z], [x, 0, z + 1], [x, H, z + 1], [x, H, z]], -1, 0, 0);
          if (dy === 1) b.mur.fyr([[x, 0, z + 1], [x + 1, 0, z + 1], [x + 1, H, z + 1], [x, H, z + 1]], 0, 0, 1);
          if (dy === -1) b.mur.fyr([[x, 0, z], [x + 1, 0, z], [x + 1, H, z], [x, H, z]], 0, 0, -1);
        }
      }
    }
    for (const del of ["golv", "mur", "murtopp", "berg"] as Del[]) {
      const g = b[del].geometri();
      if (!g) continue;
      const m = new THREE.Mesh(g, this.mat(tema, del));
      m.userData.egen = true;
      m.receiveShadow = del !== "berg";
      m.castShadow = del === "mur";
      grupp.add(m);
    }
    for (const [del, byg] of Object.entries(klyfta)) {
      const g = byg.geometri();
      if (!g) continue;
      const m = new THREE.Mesh(g, this.enkel("klyfta-" + del, K.farger.klyfta[del as "kant" | "botten"]));
      m.userData.egen = true;
      m.receiveShadow = true;
      grupp.add(m);
    }
    for (const [t, byg] of Object.entries(vatten)) {
      const g = byg.geometri();
      if (!g) continue;
      const m = new THREE.Mesh(g, this.vatten(t === "w"));
      m.userData.egen = true;
      m.receiveShadow = true;
      grupp.add(m);
    }
    if (extra.length) {
      const m = new THREE.Mesh(mergeGeometries(extra), this.enkel("ras", K.farger.ras));
      m.userData.egen = true;
      m.castShadow = true;
      grupp.add(m);
    }
    if (galler.length) {
      const m = new THREE.Mesh(mergeGeometries(galler), this.enkel("galler", K.farger.galler));
      m.userData.egen = true;
      m.castShadow = true;
      grupp.add(m);
    }
    if (tunga.length) {
      const m = new THREE.Mesh(mergeGeometries(tunga), this.enkel("tunga_gallret", K.farger.tunga_gallret));
      m.userData.egen = true;
      m.castShadow = true;
      grupp.add(m);
    }
    // Regeln på portarna med galler sitter på den sida som kan öppna dem
    // (tva.go): en bom och ett lås, så att den på fel sida ser det.
    const regler: THREE.BufferGeometry[] = [];
    for (const [gx, gy, sida] of c.galler ?? []) {
      if (c.rutor[gy * n + gx] === "=") regler.push(...regeln(ox + gx, oz + gy, gx === 0, sida));
    }
    if (regler.length) {
      const m = new THREE.Mesh(mergeGeometries(regler), this.enkel("regel", K.farger.regel));
      m.userData.egen = true;
      m.castShadow = true;
      grupp.add(m);
    }
    // Dekoren, en form per typ och färg (dekor.ts). Den syns som murarna,
    // efter sikten, så att den inte avslöjar det okända.
    const dekor = new Map<string, THREE.BufferGeometry[]>();
    const sken: Byggd["sken"] = [];
    for (const d of c.dekor ?? []) {
      dekorDelar(dekor, d, ox, oz);
      if (d.l && SKEN[d.t]) {
        const x = ox + d.x, z = oz + d.y;
        sken.push({ p: skenPlats(x, z, d.h ?? SODER, !!d.hog), x, y: z, farg: new THREE.Color(SKEN[d.t]), radie: d.l });
      }
    }
    for (const [k, lista] of dekor) {
      const [typ, nr] = k.split(":");
      const farger = DEKOR[typ] ?? ["#808080"];
      const farg = farger[Math.min(+nr, farger.length - 1)];
      const g = mergeGeometries(lista);
      if (!g) continue;
      // Det som lyser har sin andra färg självlysande: svamparnas hattar
      // och kristallerna.
      const lyser = nr === "1" && !!SKEN[typ];
      const m = new THREE.Mesh(g, lyser ? this.lysande(farg) : this.enkel("dekor" + farg, farg));
      m.userData.egen = true;
      m.castShadow = true;
      m.receiveShadow = true;
      grupp.add(m);
    }
    // Facklorna på murarna, mot kameran, och de släckta på golvet. En
    // tagen fackla lämnar ett tomt fäste, och en öppnad kista står kvar
    // öppen (docs/sparen.md).
    const facklor: Byggd["facklor"] = [];
    const kanTas: string[] = [];
    for (const [fx, fy, hall] of c.facklor) {
      const x = ox + fx, z = oz + fy;
      const tagen = borta.has(x + "," + z);
      const p = this.facklansPlats(x, z, hall);
      const f = this.fackla(p, hall, tagen);
      grupp.add(f);
      if (!tagen) {
        facklor.push({ p, x, y: z, grupp: f });
        kanTas.push(x + "," + z);
      }
      synliga.push({ x, y: z, o: f });
    }
    // Vägen upp, som syns där man har sett den, med dagsljuset som ett sken.
    if (c.uppgang) {
      const x = ox + c.uppgang.x, z = oz + c.uppgang.y;
      const u = uppgangFigur(x, z, c.uppgang.sort, this.mat(tema, "mur"), UPPGANG, (f) => this.enkel("uppgang" + f, f));
      grupp.add(u);
      synliga.push({ x, y: z, o: u });
      sken.push({ p: new THREE.Vector3(x + 0.5, 1.2, z + 0.5), x, y: z, farg: new THREE.Color(UPPGANG.ljus), radie: 2 });
    }
    for (const [fx, fy] of c.kistor ?? []) {
      const x = ox + fx, z = oz + fy;
      const oppnad = borta.has(x + "," + z);
      const k = this.kista(x, z, oppnad);
      grupp.add(k);
      if (!oppnad) kanTas.push(x + "," + z);
      synliga.push({ x, y: z, o: k });
    }
    for (const [fx, fy] of c.losa ?? []) {
      const x = ox + fx, z = oz + fy;
      if (borta.has(x + "," + z)) continue;
      const f = this.losFackla(x, z);
      grupp.add(f);
      kanTas.push(x + "," + z);
      synliga.push({ x, y: z, o: f });
    }
    this.scene.add(grupp);
    return { grupp, facklor, synliga, kanTas, sken };
  }

  // facklansPlats är var en fackla på muren (x, z) sitter, åt hållet.
  private facklansPlats(x: number, z: number, hall: number): THREE.Vector3 {
    return hall === SODER ? new THREE.Vector3(x + 0.5, H * 0.82, z + 1.06) : new THREE.Vector3(x + 1.06, H * 0.82, z + 0.5);
  }

  // vatten är vattnets yta: grunt och genomskinligt, eller djupt och
  // mörkt, med sikten som murarna.
  private vatten(djupt: boolean): THREE.Material {
    const namn = djupt ? "vatten-djupt" : "vatten-grunt";
    let m = this.material.get(namn);
    if (!m) {
      const lm = new THREE.MeshLambertMaterial({
        color: djupt ? K.farger.vatten.djupt : K.farger.vatten.grunt,
        transparent: true,
        opacity: djupt ? 0.92 : 0.6,
        depthWrite: false,
      });
      skugga(lm, { uniforms: this.ljusbild, fragmentHuvud: SIKT_HUVUD, sist: siktKod(true), nyckel: "vatten" });
      m = lm;
      this.material.set(namn, m);
    }
    return m;
  }

  // lysande är ett material som lyser av sig självt, för det som har ett
  // sken, men som syns efter sikten som allt annat.
  private lysande(farg: string): THREE.Material {
    const namn = "lysande" + farg;
    let m = this.material.get(namn);
    if (!m) {
      const lm = new THREE.MeshLambertMaterial({ color: farg, emissive: farg, emissiveIntensity: 0.9, flatShading: true });
      skugga(lm, { uniforms: this.ljusbild, fragmentHuvud: SIKT_HUVUD, sist: siktKod(false), nyckel: "lysande" });
      m = lm;
      this.material.set(namn, m);
    }
    return m;
  }

  private enkel(namn: string, farg: string): THREE.Material {
    let m = this.material.get(namn);
    if (!m) {
      const lm = new THREE.MeshLambertMaterial({ color: farg, flatShading: true });
      skugga(lm, { malad: true, uniforms: this.ljusbild, fragmentHuvud: SIKT_HUVUD, sist: siktKod(true), nyckel: "enkel" });
      m = lm;
      this.material.set(namn, m);
    }
    return m;
  }

  // kista är en kista av trä med järnband, som står på golvet.
  private kista(x: number, z: number, oppen = false): THREE.Group {
    const g = new THREE.Group();
    g.position.set(x + 0.5, 0, z + 0.5);
    g.rotation.y = ((x * 5 + z * 3) % 4) * (Math.PI / 2);
    const lada = new THREE.Mesh(geo("kistans låda", () => new THREE.BoxGeometry(0.6, 0.3, 0.4)), this.enkel("kistträ", "#7a5230"));
    lada.position.y = 0.15;
    const lock = new THREE.Mesh(geo("kistans lock", () => new THREE.CylinderGeometry(0.2, 0.2, 0.6, 10, 1, false, 0, Math.PI)), this.enkel("kistträ", "#7a5230"));
    lock.rotation.z = Math.PI / 2;
    const band = new THREE.Mesh(geo("kistans band", () => new THREE.BoxGeometry(0.62, 0.32, 0.06)), this.enkel("galler", K.farger.galler));
    band.position.y = 0.16;
    // Locket sitter på ett gångjärn baktill; en öppnad kista står med
    // locket bakåtfällt och mörkt och tomt inuti.
    const ganjarn = new THREE.Group();
    ganjarn.position.set(0, 0.3, -0.2);
    lock.position.set(0, 0, 0.2);
    ganjarn.add(lock);
    if (oppen) {
      ganjarn.rotation.x = -1.9;
      const tom = new THREE.Mesh(geo("kistans insida", () => new THREE.BoxGeometry(0.54, 0.02, 0.34)), this.enkel("kol", "#2a2220"));
      tom.position.y = 0.305;
      g.add(tom);
    }
    g.add(lada, ganjarn, band);
    g.traverse((o) => (o.castShadow = true));
    return g;
  }

  // losFackla är en släckt fackla som ligger på golvet.
  private losFackla(x: number, z: number): THREE.Group {
    const g = new THREE.Group();
    g.position.set(x + 0.5, 0.04, z + 0.5);
    g.rotation.y = ((x * 7 + z * 13) % 10) / 3;
    const skaft = new THREE.Mesh(geo("lös fackla", () => new THREE.CylinderGeometry(0.035, 0.03, 0.42, 6)), this.enkel("tra", "#5a3e24"));
    skaft.rotation.z = Math.PI / 2;
    const huvud = new THREE.Mesh(geo("lös facklas huvud", () => new THREE.CylinderGeometry(0.06, 0.05, 0.12, 6)), this.enkel("beck", "#2a2220"));
    huvud.rotation.z = Math.PI / 2;
    huvud.position.x = 0.24;
    g.add(skaft, huvud);
    g.traverse((o) => (o.castShadow = true));
    return g;
  }

  // fackla är en fackla i ett järn på muren, med en låga och ett sken, eller
  // ett tomt fäste med en förkolnad stump när den är tagen eller utbrunnen.
  private fackla(p: THREE.Vector3, hall: number, tom = false): THREE.Group {
    const g = new THREE.Group();
    g.position.copy(p);
    if (hall !== SODER) g.rotation.y = Math.PI / 2;
    const jarn = new THREE.Mesh(geo("facklejärn", () => new THREE.BoxGeometry(0.06, 0.06, 0.2)), this.enkel("galler", K.farger.galler));
    jarn.position.set(0, -0.05, -0.05);
    if (tom) {
      const stump = new THREE.Mesh(geo("fackelstump", () => new THREE.CylinderGeometry(0.03, 0.025, 0.1, 6)), this.enkel("kol", "#2a2220"));
      stump.position.set(0, -0.01, 0.0);
      stump.rotation.x = 0.35;
      g.add(jarn, stump);
      return g;
    }
    const skaft = new THREE.Mesh(geo("fackelskaft", () => new THREE.CylinderGeometry(0.035, 0.025, 0.28, 6)), this.enkel("tra", "#5a3e24"));
    skaft.position.set(0, 0.06, 0.04);
    skaft.rotation.x = 0.35;
    const laga = new THREE.Mesh(geo("låga", () => new THREE.ConeGeometry(0.07, 0.2, 6)), this.flamma);
    laga.position.set(0, 0.26, 0.09);
    laga.userData.laga = true;
    const s = new THREE.Sprite(this.skenMaterial);
    s.scale.set(1.3, 1.3, 1);
    s.position.set(0, 0.26, 0.12);
    g.add(jarn, skaft, laga, s);
    return g;
  }

  // --- Ljuset --------------------------------------------------------

  // byggLjusbilden räknar facklornas sken för området runt mitten, när
  // mitten har bytt chunk eller nya chunkar har kommit.
  private byggLjusbilden(mitt: THREE.Vector3) {
    const n = this.lage!.chunkSida;
    const r = K.bygg_radie + 1;
    const cx = Math.floor(mitt.x / n), cy = Math.floor(mitt.z / n);
    const nyckel = cx + "," + cy + "," + this.data.size + "," + this.lage!.borta.size;
    if (nyckel === this.ljusNyckel) return;
    this.ljusNyckel = nyckel;
    const ox = (cx - r) * n, oz = (cy - r) * n, s = (2 * r + 1) * n;
    const pix = new Uint8Array(s * s * 4);
    const rad = K.fackla_radie;
    for (let y = cy - r; y <= cy + r; y++) {
      for (let x = cx - r; x <= cx + r; x++) {
        const c = this.data.get(x + "," + y);
        if (!c) continue;
        const ljus = c.facklor.filter(([fx, fy]) => !this.lage!.borta.has(x * n + fx + "," + (y * n + fy))).map(([fx, fy, hall]) => [x * n + fx, y * n + fy, hall]);
        // De uppsatta facklorna i chunken lyser också.
        for (const u of this.uppsattaLjus) if (Math.floor(u.x / n) === x && Math.floor(u.y / n) === y) ljus.push([u.x, u.y, u.hall]);
        for (const [wx, wy, hall] of ljus) {
          const px = wx + (hall === SODER ? 0 : 1);
          const pz = wy + (hall === SODER ? 1 : 0);
          for (let dz = -rad; dz <= rad; dz++) {
            for (let dx = -rad; dx <= rad; dx++) {
              const tx = px + dx - ox, tz = pz + dz - oz;
              if (tx < 0 || tz < 0 || tx >= s || tz >= s) continue;
              const d = Math.hypot(dx, dz) / rad;
              if (d >= 1) continue;
              const i = (tz * s + tx) * 4;
              const v = 255 * (1 - d) * (1 - d);
              pix[i] = Math.min(255, pix[i] + v * FACKELFARG.r);
              pix[i + 1] = Math.min(255, pix[i + 1] + v * 0.62);
              pix[i + 2] = Math.min(255, pix[i + 2] + v * 0.3);
            }
          }
        }
        // Det som lyser, i sin egen färg och med sin egen radie.
        for (const d of c.dekor ?? []) {
          if (!d.l || !SKEN[d.t]) continue;
          const f = new THREE.Color(SKEN[d.t]);
          const hall = d.h ?? SODER;
          const px = x * n + d.x + (!d.hog ? 0 : hall === SODER ? 0 : 1);
          const pz = y * n + d.y + (!d.hog ? 0 : hall === SODER ? 1 : 0);
          const r: number = d.l;
          const sr = r + 0.5;
          for (let dz = -r; dz <= r; dz++) {
            for (let dx = -r; dx <= r; dx++) {
              const tx: number = px + dx - ox, tz: number = pz + dz - oz;
              if (tx < 0 || tz < 0 || tx >= s || tz >= s) continue;
              const dd = Math.hypot(dx, dz) / sr;
              if (dd >= 1) continue;
              const i = (tz * s + tx) * 4;
              const v = 255 * (1 - dd) * (1 - dd) * 0.8;
              pix[i] = Math.min(255, pix[i] + v * f.r);
              pix[i + 1] = Math.min(255, pix[i + 1] + v * f.g);
              pix[i + 2] = Math.min(255, pix[i + 2] + v * f.b);
            }
          }
        }
      }
    }
    const tex = new THREE.DataTexture(pix, s, s);
    tex.magFilter = THREE.LinearFilter;
    tex.minFilter = THREE.LinearFilter;
    tex.needsUpdate = true;
    this.ljusbild.uLjus.value.dispose();
    this.ljusbild.uLjus.value = tex;
    this.ljusbild.uUrsprung.value.set(ox, oz);
    this.ljusbild.uStorlek.value.set(s, s);
  }

  // byggSiktbilden ritar det man ser och har sett över samma område som
  // ljusbilden, när minnet har ändrats eller mitten har bytt chunk. Den
  // förra blandas in en stund.
  private byggSiktbilden(mitt: THREE.Vector3, t: number) {
    const l = this.lage!;
    const n = l.chunkSida;
    const r = K.bygg_radie + 1;
    const cx = Math.floor(mitt.x / n), cy = Math.floor(mitt.z / n);
    const nyckel = cx + "," + cy + "," + l.minne.version;
    this.ljusbild.uBlanda.value = Math.min(1, (t - this.siktTid) / TONA);
    if (nyckel === this.siktNyckel) return;
    this.siktNyckel = nyckel;
    const ox = (cx - r) * n, oz = (cy - r) * n, s = (2 * r + 1) * n;
    const pix = new Uint8Array(s * s * 4);
    for (let z = 0; z < s; z++) {
      for (let x = 0; x < s; x++) {
        const i = (z * s + x) * 4;
        if (l.minne.serNu(ox + x, oz + z)) pix[i] = 255;
        if (l.minne.harSett(ox + x, oz + z)) pix[i + 1] = 255;
      }
    }
    const tex = new THREE.DataTexture(pix, s, s);
    tex.magFilter = THREE.LinearFilter;
    tex.minFilter = THREE.LinearFilter;
    tex.needsUpdate = true;
    // Den som syntes blir den förra, som den nya tonar in över. Har mitten
    // flyttats ligger den förra fel och hoppas över.
    const u = this.ljusbild;
    const centrum = cx + "," + cy;
    if (u.uSiktForra.value !== u.uSikt.value) u.uSiktForra.value.dispose();
    u.uSiktForra.value = centrum === this.siktCentrum ? u.uSikt.value : tex;
    this.siktCentrum = centrum;
    this.ljusbild.uSikt.value = tex;
    this.siktTid = t;
    this.ljusbild.uBlanda.value = 0;
  }

  // --- Bilden --------------------------------------------------------

  private taktNu(): number {
    const l = this.lage!;
    if (l.pausad) return l.takt;
    return l.takt + Math.min(1, (performance.now() - this.mottagen) / l.taktMs);
  }

  private bild(t: number) {
    if (!this.igang) return;
    requestAnimationFrame((tt) => this.bild(tt));
    const l = this.lage;
    if (!l || !this.canvas.clientWidth) return;
    const dt = this.forraBild ? Math.min(200, t - this.forraBild) : 0;
    this.forraBild = t;
    if (dt) this.matRuta(dt);
    const takt = this.taktNu();

    // Figurerna.
    const sedda = new Set<number>();
    let jag: THREE.Vector3 | null = null;
    for (const v of l.vandrare) {
      if (v.uppe || !this.ruta(v.x, v.y)) continue;
      sedda.add(v.nr);
      const f = Math.max(0, Math.min(1, (takt - v.steg) / (v.tid || l.takterPerSteg)));
      const p = new THREE.Vector3(v.franX + (v.x - v.franX) * f + 0.5, 0, v.franY + (v.y - v.franY) * f + 0.5);
      if (v.nr === l.du) jag = p;
      this.figur(v.nr, v.klass, v.bar ?? [], p, f < 1 && (v.x !== v.franX || v.y !== v.franY), t, l.namn.get(v.nr) ?? "", v.nr === l.du);
      const a = this.aktorer.get(v.nr)!;
      this.strid(a.figur, a.vinkel, takt, v.slag, v.traffad ?? -1e9, l.taktMs);
      // Den döda faller framåt och ligger kvar.
      const modell = a.figur.grupp.userData.modell as THREE.Group | undefined;
      if (modell) modell.rotation.x = v.dod ? (Math.PI / 2.2) * Math.min(1, (takt - (v.dogTakt ?? takt)) / 6) : 0;
      a.skylt.style.opacity = v.dod ? "0.5" : "1";
      if (v.irr) {
        const q = this.ritaIrrbloss(v.nr, v.irr, takt, l.takterPerSteg, t);
        if (v.nr === l.du) jag = q; // kameran följer det egna irrblosset
      }
    }
    for (const [nr, g] of this.irrbloss) {
      if (l.vandrare.some((v) => v.nr === nr && v.irr)) continue;
      this.scene.remove(g);
      this.irrbloss.delete(nr);
    }
    this.ritaVarelser(l, takt, t);
    this.ritaHogar(l);
    this.ritaFallor(l);
    this.ritaSpar(l, takt);
    this.ritaUppsatta(l);
    this.ritaEldar(l);
    this.ritaTecken(l, jag);
    for (const [nr, a] of this.aktorer) {
      if (sedda.has(nr)) continue;
      this.scene.remove(a.figur.grupp);
      a.skylt.remove();
      this.aktorer.delete(nr);
    }

    // Kameran följer den egna vandraren.
    const mal = jag ?? (l.vandrare.length ? new THREE.Vector3(l.vandrare[0].x + 0.5, 0, l.vandrare[0].y + 0.5) : null);
    if (mal) this.kamera.glid(mal, dt || 1e6, K.folj_ms);
    this.kamera.steg(t);
    const mitt = this.kamera.mittpunkt();

    // Chunkarna nära byggs, högst en per bildruta, och de långt bort släpps.
    const n = l.chunkSida;
    const cx = Math.floor(mitt.x / n), cy = Math.floor(mitt.z / n);
    for (const k of [...this.byggda.keys()]) {
      const [x, y] = k.split(",").map(Number);
      if (Math.max(Math.abs(x - cx), Math.abs(y - cy)) > K.slapp_radie) this.slapp(k);
    }
    let narmast: Chunkvy | null = null;
    let bast = Infinity;
    for (const [k, c] of this.data) {
      if (this.byggda.has(k)) continue;
      const d = Math.max(Math.abs(c.cx - cx), Math.abs(c.cy - cy));
      if (d <= K.bygg_radie && d < bast) {
        bast = d;
        narmast = c;
      }
    }
    // Har en fackla tagits byggs chunken den låg i om.
    if (l.borta.size !== this.bortaAntal) {
      this.bortaAntal = l.borta.size;
      for (const [k, b] of [...this.byggda]) {
        if (b.kanTas.some((s) => l.borta.has(s))) this.slapp(k);
      }
    }
    if (narmast) this.byggda.set(narmast.cx + "," + narmast.cy, this.bygg(narmast));
    this.byggLjusbilden(mitt);
    this.byggSiktbilden(mitt, t);
    // Det som bara syns där man har sett.
    for (const b of this.byggda.values()) for (const s of b.synliga) s.o.visible = l.minne.harSett(s.x, s.y);

    // Facklorna fladdrar, och de närmaste lyser som riktiga ljus.
    const fladder = 0.82 + 0.1 * Math.sin(t / 97) + 0.08 * Math.sin(t / 41 + 1.3);
    this.flamma.color.setRGB(1, 0.6 * fladder + 0.12, 0.22 * fladder, THREE.SRGBColorSpace);
    this.skenMaterial.opacity = 0.5 * fladder;
    // De närmaste facklorna och skenen lyser som riktiga ljus, skenen i sin
    // egen färg och utan fladder.
    const alla: { p: THREE.Vector3; sken?: Byggd["sken"][number] }[] = [];
    for (const b of this.byggda.values()) {
      for (const f of b.facklor) if (l.minne.harSett(f.x, f.y)) alla.push({ p: f.p });
      for (const s of b.sken) if (l.minne.harSett(s.x, s.y)) alla.push({ p: s.p, sken: s });
    }
    for (const u of this.uppsattaLjus) if (l.minne.harSett(u.x, u.y)) alla.push({ p: u.p });
    for (const e of this.eldLjus) alla.push({ p: e.p });
    alla.sort((a, b) => a.p.distanceToSquared(mitt) - b.p.distanceToSquared(mitt));
    this.ljus.forEach((ljus, i) => {
      const a = alla[i];
      if (!a) {
        ljus.intensity = 0;
        return;
      }
      ljus.color.copy(a.sken ? a.sken.farg : FACKELFARG);
      ljus.distance = a.sken ? a.sken.radie * 1.8 : K.fackla_radie;
      ljus.intensity = a.sken ? K.fackla_styrka * 0.45 : K.fackla_styrka * fladder;
      ljus.position.set(a.p.x, a.p.y + 0.3, a.p.z);
    });
    // Var vandrare bär sin fackla.
    let i = 0;
    for (const [nr, a] of this.aktorer) {
      const ljus = this.egnaFacklor[i++];
      if (!ljus) break;
      ljus.position.set(a.figur.grupp.position.x, 1.7, a.figur.grupp.position.z);
      // Den egna facklan lyser så långt den räcker; den andras som full.
      // Den andras släckta fackla lyser inte, som när en sköld tagit handen.
      const slocknad = l.vandrare.find((v) => v.nr === nr)?.slocknad;
      const kvar = nr === l.du ? Math.max(0.12, l.radie / K.vandrarens_fackla.radie) : slocknad ? 0 : 1;
      ljus.distance = K.vandrarens_fackla.radie * (nr === l.du ? Math.max(0.3, kvar) : 1);
      ljus.intensity = K.vandrarens_fackla.styrka * kvar * (0.9 + 0.1 * Math.sin(t / 83 + nr)) * (nr === l.du ? this.facklanTands() : 1);
    }
    for (; i < this.egnaFacklor.length; i++) this.egnaFacklor[i].intensity = 0;

    // Skenet från den andras fackla, där den syns på avstånd.
    while (this.skenGrupp.children.length > l.sken.length) this.skenGrupp.remove(this.skenGrupp.children[0]);
    while (this.skenGrupp.children.length < l.sken.length) {
      const s = new THREE.Sprite(this.skenMaterial);
      s.scale.set(2.6, 2.6, 1);
      this.skenGrupp.add(s);
    }
    l.sken.forEach(([x, y], j) => this.skenGrupp.children[j].position.set(x + 0.5, 1.4, y + 0.5));

    // Månljuset följer kameran, så att skuggorna är skarpa där man tittar.
    this.sol.position.copy(mitt).add(new THREE.Vector3(-6, 14, 9));
    this.sol.target.position.copy(mitt);
    const sk = this.sol.shadow.camera;
    const r = this.kamera.halvhojd() * 2 + 4;
    if (sk.right !== r) {
      Object.assign(sk, { left: -r, right: r, top: r, bottom: -r, near: 1, far: 60 });
      sk.updateProjectionMatrix();
    }

    this.renderer.render(this.scene, this.kamera.cam);
    this.flyttaSkyltar();
  }

  // strid låter en figur luta sig mot det den slår, en kort stund efter
  // slaget, och rycka till när den har träffats.
  private strid(f: M.Figur, vinkel: number, takt: number, slag: number, traffad: number, taktMs: number) {
    const modell = (f.grupp.userData.modell as THREE.Group | undefined) ?? f.grupp;
    const ds = takt - slag;
    const fram = ds >= 0 && ds < 3 ? Math.sin((ds / 3) * Math.PI) * 0.22 : 0;
    // Modellen vrids med gruppen, så framåt är +z.
    modell.position.z = fram;
    void vinkel;
    const dt = takt - traffad;
    const ryck = dt >= 0 && dt < 2.5 ? Math.sin((dt / 2.5) * Math.PI * 3) * 0.06 : 0;
    modell.position.x = ryck;
    void taktMs;
  }

  // ritaVarelser flyttar varelserna man ser, låter dem slå, rycka till och
  // falla, och tar bort de som inte syns längre.
  private ritaVarelser(l: Kartlage, takt: number, t: number) {
    const sedda = new Set<number>();
    for (const e of l.varelser) {
      sedda.add(e.id);
      let v = this.varelser.get(e.id);
      if (!v) {
        const f = M.varelse(e.typ) ?? M.vandrare("", "#c4483a");
        const figur = M.miniatyr(f, 0x7a2418);
        figur.grupp.traverse((o) => (o.castShadow = true));
        this.scene.add(figur.grupp);
        v = { figur, vinkel: 0, forra: null, dog: null };
        this.varelser.set(e.id, v);
      }
      const f = Math.max(0, Math.min(1, (takt - e.steg) / e.tps));
      const p = new THREE.Vector3(e.franX + (e.x - e.franX) * f + 0.5, 0, e.franY + (e.y - e.franY) * f + 0.5);
      const gar = f < 1 && (e.x !== e.franX || e.y !== e.franY);
      // Den vänder sig åt det håll den går, eller mot vandraren den slår.
      let mal: THREE.Vector3 | null = null;
      if (gar && v.forra) mal = p.clone().sub(v.forra);
      else {
        const narmast = l.vandrare.filter((w) => !w.uppe && !w.dod).sort((a, b) => Math.abs(a.x - e.x) + Math.abs(a.y - e.y) - (Math.abs(b.x - e.x) + Math.abs(b.y - e.y)))[0];
        if (narmast && Math.abs(narmast.x - e.x) + Math.abs(narmast.y - e.y) <= 2) mal = new THREE.Vector3(narmast.x + 0.5 - p.x, 0, narmast.y + 0.5 - p.z);
      }
      if (mal && mal.lengthSq() > 1e-6) {
        let d = Math.atan2(mal.x, mal.z) - v.vinkel;
        d = Math.atan2(Math.sin(d), Math.cos(d));
        v.vinkel += d * 0.25;
      }
      v.forra = p.clone();
      v.figur.grupp.position.copy(p);
      v.figur.grupp.rotation.y = v.vinkel;
      if (e.liv <= 0) {
        // Varelsen faller på sitt eget sätt, eller framåt. Den som föll för
        // länge sedan ligger redan.
        if (v.dog === null) v.dog = e.dog !== undefined && takt - e.dog > 10 ? t - 1000 : t;
        const fall = Math.min(1, (t - v.dog) / 900);
        if (v.figur.dor) v.figur.dor(fall);
        else {
          const modell = v.figur.grupp.userData.modell as THREE.Group | undefined;
          if (modell) modell.rotation.x = (Math.PI / 2.2) * fall;
        }
      } else {
        v.figur.steg(t, gar);
        this.strid(v.figur, v.vinkel, takt, e.slag, e.traffad, l.taktMs);
      }
    }
    for (const [id, v] of this.varelser) {
      if (sedda.has(id)) continue;
      this.scene.remove(v.figur.grupp);
      this.varelser.delete(id);
    }
  }

  // ritaFallor ritar fällorna man känner till: en utlöst som den ser ut
  // när den har slagit till, och en som väntar som en mörk platta med röd
  // kant.
  private ritaFallor(l: Kartlage) {
    const nyckel = l.fallor.map((f) => `${f.x},${f.y},${f.utlost ? 1 : 0}`).join(";");
    if (nyckel === this.fallNyckel) return;
    this.fallNyckel = nyckel;
    this.fallGrupp.clear();
    for (const f of l.fallor) {
      let g: THREE.Object3D | null = f.utlost ? M.falla(f.typ) : null;
      if (!g) {
        const platta = new THREE.Mesh(geo("fallans platta", () => new THREE.BoxGeometry(0.7, 0.02, 0.7)), this.enkel("fallplatta", "#2a1c1c"));
        const kant = new THREE.Mesh(geo("fallans kant", () => new THREE.TorusGeometry(0.34, 0.025, 4, 4)), this.enkel("fallkant", "#a8402c"));
        kant.rotation.x = Math.PI / 2;
        kant.rotation.z = Math.PI / 4;
        kant.position.y = 0.02;
        const grupp = new THREE.Group();
        grupp.add(platta, kant);
        g = grupp;
      }
      g.position.set(f.x + 0.5, 0.01, f.y + 0.5);
      this.fallGrupp.add(g);
    }
  }

  // ritaTecken ritar de ristade tecknen på murarna och i golvet, och
  // texten för det närmaste när vandraren står inom två rutor.
  private ritaTecken(l: Kartlage, jag: THREE.Vector3 | null) {
    const lista = l.tecken ?? [];
    const nyckel = lista.map((t) => `${t.x},${t.y},${t.hall},${t.typ}`).join(";");
    if (nyckel !== this.teckenNyckel) {
      this.teckenNyckel = nyckel;
      this.teckenGrupp.clear();
      for (const t of lista) {
        const typ = l.teckenlista?.find((y) => y.id === t.typ);
        if (!typ) continue;
        // Pilen pekar åt hållet vandraren gick: i golvet och på en mur mot
        // söder som på kartan, på en mur mot öster med norr åt höger.
        const dx = t.dx ?? 0, dy = t.dy ?? 0;
        const vinkel = t.hall === OSTER ? Math.atan2(-dx, -dy) : Math.atan2(dy, dx);
        const m = new THREE.Mesh(geo("tecken", () => new THREE.PlaneGeometry(0.5, 0.5)), this.teckenMaterial(typ.glyf, vinkel, t.typ === "pil"));
        if (t.hall < 0) {
          m.rotation.x = -Math.PI / 2;
          m.position.set(t.x + 0.5, 0.013, t.y + 0.5);
        } else if (t.hall === SODER) {
          m.position.set(t.x + 0.5, H * 0.45, t.y + 1.005);
        } else {
          m.rotation.y = Math.PI / 2;
          m.position.set(t.x + 1.005, H * 0.45, t.y + 0.5);
        }
        m.userData.text = typ.text;
        m.userData.ruta = t.hall < 0 ? [t.x, t.y] : t.hall === SODER ? [t.x, t.y + 1] : [t.x + 1, t.y];
        this.teckenGrupp.add(m);
      }
    }
    // Texten för tecknet närmast vandraren, inom två rutor.
    let narmast: THREE.Object3D | null = null;
    let bast = 2.6;
    for (const m of this.teckenGrupp.children) {
      const [x, y] = m.userData.ruta as [number, number];
      m.visible = l.minne.harSett(x, y);
      if (!jag) continue;
      const d = Math.hypot(x + 0.5 - jag.x, y + 0.5 - jag.z);
      if (d < bast) {
        bast = d;
        narmast = m;
      }
    }
    if (!narmast) {
      this.teckenSkylt?.remove();
      this.teckenSkylt = null;
      this.teckenStalle = null;
      return;
    }
    if (!this.teckenSkylt) {
      this.teckenSkylt = document.createElement("div");
      this.teckenSkylt.className = "skylt tecken";
      this.skyltar.append(this.teckenSkylt);
    }
    this.teckenSkylt.textContent = narmast.userData.text;
    this.teckenStalle = narmast.position.clone();
  }

  // teckenMaterial är ett ristat tecken: tecknet mörkt i en ljus ring, som
  // en ristning i sten. Pilen vrids åt hållet.
  private teckenMaterial(glyf: string, vinkel: number, vrid: boolean): THREE.Material {
    const k = "tecken" + glyf + (vrid ? vinkel.toFixed(2) : "");
    let m = this.material.get(k);
    if (m) return m;
    const c = document.createElement("canvas");
    c.width = c.height = 128;
    const g = c.getContext("2d")!;
    g.translate(64, 64);
    g.strokeStyle = "rgba(240, 222, 180, .55)";
    g.lineWidth = 6;
    g.beginPath();
    g.arc(0, 0, 54, 0, Math.PI * 2);
    g.stroke();
    if (vrid) g.rotate(vinkel);
    g.fillStyle = "rgba(30, 20, 12, .9)";
    g.font = "bold 72px Georgia, serif";
    g.textAlign = "center";
    g.textBaseline = "middle";
    g.fillText(glyf, 0, 4);
    const tex = new THREE.CanvasTexture(c);
    tex.colorSpace = THREE.SRGBColorSpace;
    m = new THREE.MeshBasicMaterial({ map: tex, transparent: true, depthWrite: false, polygonOffset: true, polygonOffsetFactor: -2 });
    this.material.set(k, m);
    return m;
  }

  // ritaUppsatta ritar facklorna vandrarna har satt upp, tända eller
  // utbrunna, när de har ändrats. De tända lyser som väggfacklorna.
  private ritaUppsatta(l: Kartlage) {
    const lista = l.uppsatta ?? [];
    const nyckel = lista.map((u) => `${u.x},${u.y},${u.tand ? 1 : 0}`).join(";");
    for (const c of this.uppsattGrupp.children) c.visible = l.minne.harSett(c.userData.x, c.userData.y);
    if (nyckel === this.uppsattNyckel) return;
    this.uppsattNyckel = nyckel;
    this.ljusNyckel = ""; // ljusbilden räknas om
    this.uppsattGrupp.clear();
    this.uppsattaLjus = [];
    for (const u of lista) {
      const p = this.facklansPlats(u.x, u.y, u.hall);
      const f = this.fackla(p, u.hall, !u.tand);
      f.userData.x = u.x;
      f.userData.y = u.y;
      f.visible = l.minne.harSett(u.x, u.y);
      this.uppsattGrupp.add(f);
      if (u.tand) this.uppsattaLjus.push({ p, x: u.x, y: u.y, hall: u.hall });
    }
  }

  // ritaEldar ritar lågorna i eldstäderna som brinner, när de har ändrats.
  // De lyser som en fackla.
  private ritaEldar(l: Kartlage) {
    const lista = l.eldar ?? [];
    const nyckel = lista.map(([x, y]) => x + "," + y).join(";");
    if (nyckel === this.eldNyckel) return;
    this.eldNyckel = nyckel;
    this.eldGrupp.clear();
    this.eldLjus = [];
    for (const [x, y] of lista) {
      const g = new THREE.Group();
      g.position.set(x + 0.5, 0, y + 0.5);
      for (const [dx, dz, h] of [[0, 0, 0.42], [0.1, 0.06, 0.3], [-0.09, 0.05, 0.28], [0.02, -0.1, 0.26]]) {
        const laga = new THREE.Mesh(geo("eldlåga" + h, () => new THREE.ConeGeometry(0.09, h, 6)), this.flamma);
        laga.position.set(dx, 0.08 + h / 2, dz);
        laga.userData.laga = true;
        g.add(laga);
      }
      const s = new THREE.Sprite(this.skenMaterial);
      s.scale.set(2.2, 2.2, 1);
      s.position.set(0, 0.35, 0);
      g.add(s);
      this.eldGrupp.add(g);
      this.eldLjus.push({ p: new THREE.Vector3(x + 0.5, 0.6, y + 0.5), x, y });
    }
  }

  // ritaSpar ritar den andras fotspår, blekare ju äldre de är, när de eller
  // deras ålder har ändrats.
  private ritaSpar(l: Kartlage, takt: number) {
    const langd = (sparen.sparen.fotspar_sekunder * 1000) / l.taktMs;
    const spar = l.spar ?? [];
    const alder = (s: { takt: number }) => Math.min(SPAR_OPACITET.length - 1, Math.floor(((takt - s.takt) / langd) * SPAR_OPACITET.length));
    const nyckel = spar.map((s) => `${s.x},${s.y},${s.takt},${alder(s)}`).join(";");
    if (nyckel === this.sparNyckel) return;
    this.sparNyckel = nyckel;
    const antal = this.sparFormer.map(() => 0);
    const m4 = new THREE.Matrix4();
    const q = new THREE.Quaternion();
    const upp = new THREE.Vector3(0, 1, 0);
    const farg = new THREE.Color();
    for (const s of spar) {
      const i = alder(s);
      const form = this.sparFormer[i];
      if (antal[i] >= 512) continue;
      q.setFromAxisAngle(upp, Math.atan2(-s.dx, -s.dy));
      m4.compose(new THREE.Vector3(s.x + 0.5, 0.012, s.y + 0.5), q, new THREE.Vector3(1, 1, 1));
      form.setMatrixAt(antal[i], m4);
      form.setColorAt(antal[i], farg.set(platsfarg(s.nr)));
      antal[i]++;
    }
    this.sparFormer.forEach((f, i) => {
      f.count = antal[i];
      f.instanceMatrix.needsUpdate = true;
      if (f.instanceColor) f.instanceColor.needsUpdate = true;
    });
  }

  // ritaHogar ritar guldet och packningarna man ser, när de har ändrats.
  private ritaHogar(l: Kartlage) {
    const nyckel = l.hogar.map((h) => `${h.x},${h.y},${h.guld},${h.facklor},${h.foremal?.length ?? 0}`).join(";");
    if (nyckel === this.hogNyckel) return;
    this.hogNyckel = nyckel;
    this.hogGrupp.clear();
    for (const h of l.hogar) {
      const g = new THREE.Group();
      g.position.set(h.x + 0.5, 0, h.y + 0.5);
      if (h.dod) {
        const packe = new THREE.Mesh(geo("packning", () => new THREE.BoxGeometry(0.42, 0.26, 0.32)), this.enkel("packning", "#6a4a2a"));
        packe.position.y = 0.13;
        packe.rotation.y = 0.5;
        g.add(packe);
      }
      // Föremål någon har släppt eller som en varelse tappade, som ett litet
      // knyte; i en öppen kista ligger de i kistan.
      if (!h.kista && !h.dod && (h.foremal?.length ?? 0) > 0) {
        const knyte = new THREE.Mesh(geo("knyte", () => new THREE.DodecahedronGeometry(0.16, 0)), this.enkel("knyte", "#9a7a4a"));
        knyte.position.set(-0.12, 0.13, 0.1);
        knyte.scale.y = 0.75;
        g.add(knyte);
      }
      if (h.guld > 0) {
        const mynt = this.enkel("guld", "#e8b84a");
        for (let i = 0; i < Math.min(6, 1 + Math.floor(h.guld / 10)); i++) {
          const m = new THREE.Mesh(geo("mynt", () => new THREE.CylinderGeometry(0.09, 0.09, 0.03, 10)), mynt);
          m.position.set(Math.sin(i * 2.4) * 0.14, 0.02 + (i % 3) * 0.03, Math.cos(i * 2.4) * 0.14);
          g.add(m);
        }
      }
      g.traverse((o) => (o.castShadow = true));
      this.hogGrupp.add(g);
      // Facklor som någon har lagt, eller som den döda bar.
      for (let i = 0; i < Math.min(3, h.facklor); i++) {
        const f = this.losFackla(h.x, h.y);
        f.position.x += (i - 1) * 0.12;
        f.position.z += (i % 2) * 0.1;
        this.hogGrupp.add(f);
      }
    }
  }

  // figur flyttar vandrarens figur dit den är, vänder den åt det håll den
  // går och låter den gå.
  private figur(nr: number, klass: string, bar: string[], p: THREE.Vector3, gar: boolean, t: number, namn: string, egen: boolean) {
    let a = this.aktorer.get(nr);
    const nyckel = klass + "|" + bar.join(",");
    if (a && a.klass !== nyckel) {
      // En ny vandring med en annan klass, eller något nytt på sig
      // (dockan): en ny figur.
      this.scene.remove(a.figur.grupp);
      a.skylt.remove();
      this.aktorer.delete(nr);
      a = undefined;
    }
    if (!a) {
      const farg = platsfarg(nr);
      const figur = M.miniatyr(M.vandrare(klass, farg, bar), farg);
      figur.grupp.traverse((o) => (o.castShadow = true));
      this.scene.add(figur.grupp);
      const skylt = document.createElement("div");
      skylt.className = "skylt" + (egen ? " egen" : "");
      skylt.textContent = namn;
      this.skyltar.append(skylt);
      a = { figur, skylt, vinkel: Math.PI / 4, forra: null, klass: nyckel };
      this.aktorer.set(nr, a);
    }
    if (a.forra && gar) {
      const dx = p.x - a.forra.x, dz = p.z - a.forra.z;
      if (Math.abs(dx) + Math.abs(dz) > 1e-4) {
        const mal = Math.atan2(dx, dz);
        let d = mal - a.vinkel;
        d = Math.atan2(Math.sin(d), Math.cos(d));
        a.vinkel += d * 0.25;
      }
    }
    a.forra = p.clone();
    a.figur.grupp.position.copy(p);
    a.figur.grupp.rotation.y = a.vinkel;
    a.figur.steg(t, gar);
    if (a.skylt.textContent !== namn) a.skylt.textContent = namn;
  }

  // ritaIrrbloss ritar irrblosset: ett blåvitt ljus som svävar och glider
  // mellan rutorna. Svarar med var det är.
  private ritaIrrbloss(nr: number, irr: NonNullable<Vandrarvy["irr"]>, takt: number, tps: number, t: number): THREE.Vector3 {
    let g = this.irrbloss.get(nr);
    if (!g) {
      g = new THREE.Group();
      const karna = new THREE.Mesh(new THREE.SphereGeometry(0.12, 10, 8), this.lysande("#dff4ff"));
      const holje = new THREE.Mesh(
        new THREE.SphereGeometry(0.26, 12, 10),
        new THREE.MeshBasicMaterial({ color: 0x8fd0ff, transparent: true, opacity: 0.25, depthWrite: false }),
      );
      const sken = new THREE.PointLight(0x9fd8ff, 1.4, 3.5, 1.6);
      g.add(karna, holje, sken);
      this.scene.add(g);
      this.irrbloss.set(nr, g);
    }
    const f = Math.max(0, Math.min(1, (takt - irr.steg) / tps));
    const p = new THREE.Vector3(irr.franX + (irr.x - irr.franX) * f + 0.5, 0, irr.franY + (irr.y - irr.franY) * f + 0.5);
    g.position.set(p.x, 0.7 + Math.sin(t / 400 + nr) * 0.08, p.z);
    g.rotation.y = t / 900;
    return p;
  }

  private flyttaSkyltar() {
    const r = this.canvas.getBoundingClientRect();
    if (this.teckenSkylt && this.teckenStalle) {
      const q = this.kamera.skarmpunkt(this.teckenStalle);
      this.teckenSkylt.style.transform = `translate(${q.x - r.left}px, ${q.y - r.top - 30}px) translateX(-50%)`;
    }
    for (const a of this.aktorer.values()) {
      const q = this.kamera.skarmpunkt(a.figur.grupp.position);
      a.skylt.style.transform = `translate(${q.x - r.left}px, ${q.y - r.top + 6}px) translateX(-50%)`;
    }
  }

  // matRuta räknar hur lång tid bildrutorna tar och går lättare om kartan
  // går trögt: inga konturer eller skuggor och lägre upplösning.
  private matRuta(dt: number) {
    if (this.lag || dt > 500) return; // en lång paus är en dold flik, inte trögt
    this.rutor.push(dt);
    if (this.rutor.length < 40) return;
    const sorterade = this.rutor.sort((a, b) => a - b);
    const median = sorterade[Math.floor(sorterade.length / 2)];
    this.rutor = [];
    if (median <= K.trogt_ms) return;
    this.lag = true;
    konturer(false);
    this.renderer.shadowMap.enabled = false;
    this.sol.castShadow = false;
    this.renderer.setPixelRatio(1);
    this.anpassa();
    console.info("Kartan går lättare: inga konturer eller skuggor och lägre upplösning.");
  }

  ar_latt(): boolean {
    return this.lag;
  }
}

// --- Formerna --------------------------------------------------------

const geometrier = new Map<string, THREE.BufferGeometry>();
function geo(k: string, gor: () => THREE.BufferGeometry): THREE.BufferGeometry {
  let g = geometrier.get(k);
  if (!g) {
    g = gor();
    geometrier.set(k, g);
  }
  return g;
}

// ras är en hög med stenar på rutan, med en fast slump efter läget.
function ras(x: number, z: number): THREE.BufferGeometry[] {
  let s = (x * 73856093) ^ (z * 19349663);
  const slump = () => {
    s = (s * 1103515245 + 12345) & 0x7fffffff;
    return s / 0x7fffffff;
  };
  const ut: THREE.BufferGeometry[] = [];
  for (let i = 0; i < 7; i++) {
    const r = 0.14 + slump() * 0.16;
    const g = new THREE.DodecahedronGeometry(r, 0);
    g.rotateY(slump() * 6);
    g.translate(x + 0.2 + slump() * 0.6, r * 0.6 + (i > 4 ? 0.2 : 0), z + 0.2 + slump() * 0.6);
    ut.push(g.index ? g.toNonIndexed() : g);
  }
  return ut;
}

// gallret är järnstänger tvärs över rutan, längs z när porten är i en
// östra eller västra kant.
function gallret(x: number, z: number, langsZ: boolean): THREE.BufferGeometry[] {
  const ut: THREE.BufferGeometry[] = [];
  for (let i = 0; i < 5; i++) {
    const g = new THREE.BoxGeometry(0.06, H * 1.1, 0.06);
    const t = 0.1 + i * 0.2;
    g.translate(langsZ ? x + 0.5 : x + t, (H * 1.1) / 2, langsZ ? z + t : z + 0.5);
    ut.push(g);
  }
  const tvar = new THREE.BoxGeometry(langsZ ? 0.06 : 1, 0.06, langsZ ? 1 : 0.06);
  tvar.translate(x + 0.5, H * 0.95, z + 0.5);
  ut.push(tvar);
  return ut;
}

// tungaGallret är det tunga gallret (tva.go): tjocka stänger, nästan ända
// ner, och två tvärslåar, tvärs över rutan längs z när langsZ är sant.
function tungaGallret(x: number, z: number, langsZ: boolean): THREE.BufferGeometry[] {
  const ut: THREE.BufferGeometry[] = [];
  for (let i = 0; i < 4; i++) {
    const g = new THREE.BoxGeometry(0.11, H * 1.15, 0.11);
    const t = 0.14 + i * 0.24;
    g.translate(langsZ ? x + 0.5 : x + t, (H * 1.15) / 2, langsZ ? z + t : z + 0.5);
    ut.push(g);
  }
  for (const h of [0.35, 0.9]) {
    const tvar = new THREE.BoxGeometry(langsZ ? 0.14 : 1, 0.1, langsZ ? 1 : 0.14);
    tvar.translate(x + 0.5, H * h, z + 0.5);
    ut.push(tvar);
  }
  return ut;
}

// regeln är bommen och låset på ett galler (tva.go), på den sida som kan
// öppna det: sida 0 är norr eller väster. vast är sant för ett galler i en
// kant i väster, där sidorna är väster och öster.
function regeln(x: number, z: number, vast: boolean, sida: number): THREE.BufferGeometry[] {
  const ut: THREE.BufferGeometry[] = [];
  const ut0 = sida === 0 ? -0.08 : 1.08;
  const bom = new THREE.BoxGeometry(vast ? 0.06 : 0.9, 0.08, vast ? 0.9 : 0.06);
  bom.translate(vast ? x + ut0 : x + 0.5, H * 0.5, vast ? z + 0.5 : z + ut0);
  ut.push(bom);
  const las = new THREE.BoxGeometry(0.16, 0.18, 0.16);
  las.translate(vast ? x + ut0 : x + 0.5, H * 0.5, vast ? z + 0.5 : z + ut0);
  ut.push(las);
  return ut;
}

// trappa är trappan upp vid ingången: steg som stiger bort från kameran,
// och ett ljus uppifrån i vandrarens färg.
function trappa(x: number, z: number, nr: number, sten: THREE.Material): THREE.Group {
  const g = new THREE.Group();
  for (let i = 0; i < 4; i++) {
    const h = 0.1 + i * 0.12;
    const steg = new THREE.Mesh(new THREE.BoxGeometry(0.8, h, 0.2), sten);
    steg.position.set(x + 0.5, h / 2, z + 0.8 - i * 0.2);
    steg.castShadow = steg.receiveShadow = true;
    g.add(steg);
  }
  const ljus = new THREE.Mesh(
    new THREE.CylinderGeometry(0.42, 0.5, 6, 16, 1, true),
    new THREE.MeshBasicMaterial({ color: platsfarg(nr), transparent: true, opacity: 0.12, depthWrite: false, blending: THREE.AdditiveBlending, side: THREE.DoubleSide }),
  );
  ljus.position.set(x + 0.5, 3, z + 0.5);
  g.add(ljus);
  return g;
}
