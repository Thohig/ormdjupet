// Dekoren (docs/miljoerna.md): saker som bara syns och inte gör något i
// spelet, som generatorn lägger ut efter temat (teman.go). En låg sak ligger
// på golvrutan intill en mur; en hög står i en murruta mot golvet framför,
// som vetter mot kameran åt söder eller öster, som facklorna. Varje sak är
// några enkla former, och kartan slår ihop alla med samma färg i en chunk
// till en enda form. Färgerna står i data/kartan.json.
import * as THREE from "three";

// Dekorvy är en sak som kvällen skickar med chunken (ChunkDekor i teman.go).
export type Dekorvy = { x: number; y: number; hog?: boolean; h?: number; v?: number; t: string; l?: number };

// Delar är formerna för en sak, efter färgens nummer i kartan.json.
type Delar = Map<number, THREE.BufferGeometry[]>;

const SODER = 0;

// En fast slump efter läget, så att samma sak ser likadan ut varje gång.
function slumpFor(x: number, z: number): () => number {
  let s = ((x * 73856093) ^ (z * 19349663) ^ 0x5bd1e995) & 0x7fffffff;
  return () => {
    s = (s * 1103515245 + 12345) & 0x7fffffff;
    return s / 0x7fffffff;
  };
}

function lagg(delar: Delar, farg: number, g: THREE.BufferGeometry) {
  const l = delar.get(farg) ?? [];
  l.push(g.index ? g.toNonIndexed() : g);
  delar.set(farg, l);
}

// Formerna för varje typ, byggda kring rutans mitt (0, 0) på golvet. En hög
// sak står med baksidan mot -z, och vrids sedan mot sitt håll.
const typer: Record<string, (d: Delar, s: () => number) => void> = {
  ben(d, s) {
    for (let i = 0; i < 3; i++) {
      const g = new THREE.CylinderGeometry(0.025, 0.025, 0.28 + s() * 0.12, 5);
      g.rotateZ(Math.PI / 2);
      g.rotateY(s() * 6);
      g.translate((s() - 0.5) * 0.4, 0.03, (s() - 0.5) * 0.4);
      lagg(d, 0, g);
    }
    const skalle = new THREE.SphereGeometry(0.08, 6, 5);
    skalle.translate((s() - 0.5) * 0.3, 0.07, (s() - 0.5) * 0.3);
    lagg(d, 0, skalle);
  },
  spillror(d, s) {
    for (let i = 0; i < 4; i++) {
      const r = 0.06 + s() * 0.08;
      const g = new THREE.DodecahedronGeometry(r, 0);
      g.rotateY(s() * 6);
      g.translate((s() - 0.5) * 0.6, r * 0.6, (s() - 0.5) * 0.6);
      lagg(d, i % 2, g);
    }
  },
  skarvor(d, s) {
    for (let i = 0; i < 4; i++) {
      const g = new THREE.CylinderGeometry(0.09, 0.09, 0.03, 6, 1, false, 0, 1.2 + s());
      g.rotateY(s() * 6);
      g.translate((s() - 0.5) * 0.5, 0.015, (s() - 0.5) * 0.5);
      lagg(d, i % 2, g);
    }
  },
  spindelvav(d, s) {
    const g = new THREE.CircleGeometry(0.3, 6, 0, Math.PI / 2);
    g.rotateX(-0.3 - s() * 0.4);
    g.translate(-0.48, 0.3, -0.48);
    lagg(d, 0, g);
  },
  svamp(d, s) {
    for (let i = 0; i < 3; i++) {
      const h = 0.06 + s() * 0.08;
      const fot = new THREE.CylinderGeometry(0.018, 0.022, h, 5);
      const px = (s() - 0.5) * 0.5, pz = (s() - 0.5) * 0.5;
      fot.translate(px, h / 2, pz);
      lagg(d, 0, fot);
      const hatt = new THREE.SphereGeometry(0.05 + s() * 0.03, 7, 4, 0, Math.PI * 2, 0, Math.PI / 2);
      hatt.translate(px, h, pz);
      lagg(d, 1, hatt);
    }
  },
  rotter(d, s) {
    for (let i = 0; i < 3; i++) {
      const g = new THREE.CylinderGeometry(0.02, 0.035, 0.6, 5);
      g.rotateZ(Math.PI / 2 - 0.15);
      g.rotateY(s() * 6);
      g.translate((s() - 0.5) * 0.3, 0.04, (s() - 0.5) * 0.3);
      lagg(d, 0, g);
    }
  },
  malm(d, s) {
    for (let i = 0; i < 5; i++) {
      const r = 0.05 + s() * 0.06;
      const g = new THREE.OctahedronGeometry(r, 0);
      g.rotateY(s() * 6);
      g.translate((s() - 0.5) * 0.5, r * 0.7, (s() - 0.5) * 0.5);
      lagg(d, i === 0 ? 1 : 0, g);
    }
  },
  urna(d) {
    const kropp = new THREE.CylinderGeometry(0.12, 0.09, 0.32, 8);
    kropp.translate(0, 0.2, 0);
    lagg(d, 0, kropp);
    const hals = new THREE.CylinderGeometry(0.07, 0.12, 0.08, 8);
    hals.translate(0, 0.4, 0);
    lagg(d, 1, hals);
    const fot = new THREE.CylinderGeometry(0.08, 0.1, 0.04, 8);
    fot.translate(0, 0.02, 0);
    lagg(d, 1, fot);
  },
  staty(d) {
    const sockel = new THREE.BoxGeometry(0.34, 0.14, 0.3);
    sockel.translate(0, 0.07, 0);
    lagg(d, 1, sockel);
    const kropp = new THREE.CylinderGeometry(0.08, 0.12, 0.42, 7);
    kropp.translate(0, 0.35, 0);
    lagg(d, 0, kropp);
    const huvud = new THREE.SphereGeometry(0.07, 7, 5);
    huvud.translate(0, 0.63, 0);
    lagg(d, 0, huvud);
  },
  stotta(d) {
    for (const x of [-0.38, 0.38]) {
      const stolpe = new THREE.BoxGeometry(0.08, 0.7, 0.08);
      stolpe.translate(x, 0.35, 0);
      lagg(d, 0, stolpe);
    }
    const bjalke = new THREE.BoxGeometry(0.9, 0.08, 0.1);
    bjalke.translate(0, 0.7, 0);
    lagg(d, 1, bjalke);
  },
  droppsten(d, s) {
    for (let i = 0; i < 3; i++) {
      const h = 0.25 + s() * 0.35;
      const g = new THREE.ConeGeometry(0.06 + s() * 0.05, h, 6);
      g.translate((s() - 0.5) * 0.4, h / 2, (s() - 0.5) * 0.2);
      lagg(d, i % 2, g);
    }
  },
  eldstad(d, s) {
    // En ring av stenar kring svart kol, sedan länge kall.
    for (let i = 0; i < 8; i++) {
      const v = (i / 8) * Math.PI * 2;
      const g = new THREE.DodecahedronGeometry(0.06 + s() * 0.03, 0);
      g.translate(Math.cos(v) * 0.24, 0.05, Math.sin(v) * 0.24);
      lagg(d, 0, g);
    }
    const kol = new THREE.CylinderGeometry(0.17, 0.19, 0.04, 8);
    kol.translate(0, 0.02, 0);
    lagg(d, 1, kol);
  },
  talt(d) {
    // Ett lågt tält av duk, med en stång i mitten.
    const duk = new THREE.ConeGeometry(0.38, 0.5, 4);
    duk.rotateY(Math.PI / 4);
    duk.translate(0, 0.25, 0);
    lagg(d, 0, duk);
    const stang = new THREE.CylinderGeometry(0.02, 0.02, 0.62, 5);
    stang.translate(0, 0.31, 0);
    lagg(d, 1, stang);
  },
  tron(d) {
    // En tron av sten mot muren, med en sliten röd dyna.
    const fot = new THREE.BoxGeometry(0.5, 0.12, 0.42);
    fot.translate(0, 0.06, 0);
    lagg(d, 0, fot);
    const sits = new THREE.BoxGeometry(0.42, 0.22, 0.34);
    sits.translate(0, 0.23, 0.02);
    lagg(d, 0, sits);
    const rygg = new THREE.BoxGeometry(0.46, 0.75, 0.08);
    rygg.translate(0, 0.55, -0.16);
    lagg(d, 0, rygg);
    for (const x of [-0.2, 0.2]) {
      const arm = new THREE.BoxGeometry(0.06, 0.12, 0.3);
      arm.translate(x, 0.4, 0.02);
      lagg(d, 0, arm);
    }
    const dyna = new THREE.BoxGeometry(0.34, 0.04, 0.28);
    dyna.translate(0, 0.36, 0.03);
    lagg(d, 1, dyna);
  },
  faror(d, s) {
    // Djupa fåror i stenen, tre i bredd, som om något har dragits fram här.
    for (let i = -1; i <= 1; i++) {
      const g = new THREE.BoxGeometry(0.05, 0.012, 0.9);
      g.rotateY((s() - 0.5) * 0.15);
      g.translate(i * 0.14, 0.006, 0);
      lagg(d, 0, g);
    }
  },
  kristall(d, s) {
    // En sten med kristaller som sticker upp, och lyser (docs/miljoerna-b.md).
    const sten = new THREE.DodecahedronGeometry(0.16, 0);
    sten.scale(1.3, 0.6, 1);
    sten.translate(0, 0.08, 0);
    lagg(d, 0, sten);
    for (let i = 0; i < 4; i++) {
      const h = 0.25 + s() * 0.3;
      const g = new THREE.OctahedronGeometry(0.06, 0);
      g.scale(1, h / 0.12, 1);
      g.rotateZ((s() - 0.5) * 0.7);
      g.rotateX((s() - 0.5) * 0.5);
      g.translate((s() - 0.5) * 0.25, 0.1 + h / 2, (s() - 0.5) * 0.15);
      lagg(d, 1, g);
    }
  },
  jattesvamp(d, s) {
    const h = 0.45 + s() * 0.25;
    const fot = new THREE.CylinderGeometry(0.05, 0.07, h, 6);
    fot.translate(0, h / 2, 0);
    lagg(d, 0, fot);
    const hatt = new THREE.SphereGeometry(0.24, 9, 5, 0, Math.PI * 2, 0, Math.PI / 2);
    hatt.scale(1, 0.6, 1);
    hatt.translate(0, h, 0);
    lagg(d, 1, hatt);
  },
  // Rumsrollernas inredning (docs/rummen.md). En sak längs rummets mitt
  // fyller hela rutan åt x-hållet, så att flera i rad blir ett långbord
  // eller en räls; vridningen lägger den åt z-hållet.
  langbord(d) {
    const skiva = new THREE.BoxGeometry(1, 0.06, 0.62);
    skiva.translate(0, 0.38, 0);
    lagg(d, 0, skiva);
    for (const z of [-0.24, 0.24]) {
      const ben = new THREE.BoxGeometry(0.07, 0.35, 0.07);
      ben.translate(0, 0.175, z);
      lagg(d, 1, ben);
    }
  },
  bank(d) {
    const sits = new THREE.BoxGeometry(0.9, 0.05, 0.24);
    sits.translate(0, 0.24, 0);
    lagg(d, 0, sits);
    for (const x of [-0.35, 0.35]) {
      const ben = new THREE.BoxGeometry(0.06, 0.22, 0.2);
      ben.translate(x, 0.11, 0);
      lagg(d, 0, ben);
    }
  },
  karl(d, s) {
    for (let i = 0; i < 3; i++) {
      const r = 0.06 + s() * 0.04;
      const g = new THREE.CylinderGeometry(r, r * 0.8, r * 1.6, 7);
      g.translate((s() - 0.5) * 0.4, r * 0.8, (s() - 0.5) * 0.4);
      lagg(d, i === 0 ? 1 : 0, g);
    }
  },
  bokhylla(d, s) {
    const stomme = new THREE.BoxGeometry(0.8, 0.9, 0.24);
    stomme.translate(0, 0.45, -0.1);
    lagg(d, 0, stomme);
    for (let hylla = 0; hylla < 3; hylla++) {
      let x = -0.34;
      while (x < 0.3) {
        const b = 0.04 + s() * 0.05, h = 0.16 + s() * 0.08;
        const bok = new THREE.BoxGeometry(b, h, 0.16);
        bok.translate(x + b / 2, 0.1 + hylla * 0.28 + h / 2, 0.04);
        lagg(d, s() < 0.5 ? 1 : 2, bok);
        x += b + 0.01;
      }
    }
  },
  pulpet(d) {
    const fot = new THREE.CylinderGeometry(0.05, 0.08, 0.5, 6);
    fot.translate(0, 0.25, 0);
    lagg(d, 0, fot);
    const skiva = new THREE.BoxGeometry(0.36, 0.04, 0.28);
    skiva.rotateX(-0.4);
    skiva.translate(0, 0.52, 0);
    lagg(d, 0, skiva);
    const bok = new THREE.BoxGeometry(0.26, 0.02, 0.18);
    bok.rotateX(-0.4);
    bok.translate(0, 0.55, 0);
    lagg(d, 1, bok);
  },
  altare(d) {
    const sten = new THREE.BoxGeometry(0.8, 0.42, 0.42);
    sten.translate(0, 0.21, 0);
    lagg(d, 0, sten);
    const duk = new THREE.BoxGeometry(0.84, 0.02, 0.3);
    duk.translate(0, 0.43, 0);
    lagg(d, 1, duk);
    for (const x of [-0.28, 0.28]) {
      const ljus = new THREE.CylinderGeometry(0.025, 0.025, 0.14, 6);
      ljus.translate(x, 0.51, 0);
      lagg(d, 1, ljus);
    }
  },
  vapenstall(d) {
    const ram = new THREE.BoxGeometry(0.7, 0.06, 0.12);
    ram.translate(0, 0.62, -0.12);
    lagg(d, 0, ram);
    for (const x of [-0.25, 0, 0.25]) {
      const spjut = new THREE.CylinderGeometry(0.015, 0.015, 0.8, 5);
      spjut.rotateX(0.15);
      spjut.translate(x, 0.4, -0.08);
      lagg(d, 0, spjut);
      const udd = new THREE.ConeGeometry(0.03, 0.1, 5);
      udd.translate(x, 0.84, -0.02);
      lagg(d, 1, udd);
    }
  },
  rustning(d) {
    const fot = new THREE.BoxGeometry(0.3, 0.06, 0.22);
    fot.translate(0, 0.03, -0.05);
    lagg(d, 1, fot);
    const ben = new THREE.CylinderGeometry(0.1, 0.08, 0.36, 7);
    ben.translate(0, 0.24, -0.05);
    lagg(d, 0, ben);
    const kropp = new THREE.CylinderGeometry(0.12, 0.14, 0.3, 7);
    kropp.translate(0, 0.57, -0.05);
    lagg(d, 0, kropp);
    const hjalm = new THREE.SphereGeometry(0.09, 7, 5);
    hjalm.translate(0, 0.8, -0.05);
    lagg(d, 0, hjalm);
  },
  stenkista(d) {
    const lada = new THREE.BoxGeometry(0.8, 0.3, 0.44);
    lada.translate(0, 0.15, 0);
    lagg(d, 0, lada);
    const lock = new THREE.BoxGeometry(0.86, 0.08, 0.5);
    lock.translate(0, 0.34, 0);
    lagg(d, 1, lock);
  },
  stenkista_oppen(d) {
    const lada = new THREE.BoxGeometry(0.8, 0.3, 0.44);
    lada.translate(0, 0.15, 0);
    lagg(d, 0, lada);
    const tom = new THREE.BoxGeometry(0.7, 0.02, 0.34);
    tom.translate(0, 0.305, 0);
    lagg(d, 1, tom);
    const lock = new THREE.BoxGeometry(0.86, 0.08, 0.5);
    lock.rotateZ(0.5);
    lock.translate(0.5, 0.2, 0.1);
    lagg(d, 0, lock);
  },
  skallvagg(d, s) {
    for (let y = 0; y < 4; y++) {
      for (let x = 0; x < 4; x++) {
        const skalle = new THREE.SphereGeometry(0.07, 6, 5);
        skalle.translate(-0.3 + x * 0.2 + (y % 2) * 0.08, 0.12 + y * 0.18, -0.1 + s() * 0.03);
        lagg(d, 0, skalle);
        const oga = new THREE.BoxGeometry(0.06, 0.025, 0.02);
        oga.translate(-0.3 + x * 0.2 + (y % 2) * 0.08, 0.13 + y * 0.18, -0.03);
        lagg(d, 1, oga);
      }
    }
  },
  rals(d) {
    for (const z of [-0.18, 0.18]) {
      const skena = new THREE.BoxGeometry(1, 0.04, 0.04);
      skena.translate(0, 0.05, z);
      lagg(d, 0, skena);
    }
    for (const x of [-0.25, 0.25]) {
      const sliper = new THREE.BoxGeometry(0.12, 0.03, 0.56);
      sliper.translate(x, 0.015, 0);
      lagg(d, 1, sliper);
    }
  },
  vagn(d) {
    const korg = new THREE.BoxGeometry(0.6, 0.3, 0.42);
    korg.translate(0, 0.3, 0);
    lagg(d, 0, korg);
    for (const x of [-0.2, 0.2]) {
      for (const z of [-0.18, 0.18]) {
        const hjul = new THREE.CylinderGeometry(0.08, 0.08, 0.04, 8);
        hjul.rotateX(Math.PI / 2);
        hjul.translate(x, 0.1, z);
        lagg(d, 1, hjul);
      }
    }
  },
  // Gruvbanan (docs/vagnen.md, banan.go). Kurvan binder ihop rutans
  // västra och norra sida, och vrids ett kvarts varv i taget.
  ralskurva(d) {
    const bitar = 6;
    for (const radie of [0.32, 0.68]) {
      for (let i = 0; i < bitar; i++) {
        const v = ((i + 0.5) / bitar) * (Math.PI / 2);
        const langd = (radie * Math.PI) / 2 / bitar + 0.01;
        const g = new THREE.BoxGeometry(langd, 0.04, 0.04);
        g.rotateY(v);
        g.translate(-0.5 + Math.sin(v) * radie, 0.05, -0.5 + Math.cos(v) * radie);
        lagg(d, 0, g);
      }
    }
    for (const v of [0.25, 0.75].map((t) => t * (Math.PI / 2))) {
      const g = new THREE.BoxGeometry(0.12, 0.03, 0.56);
      g.rotateY(v);
      g.translate(-0.5 + Math.sin(v) * 0.5, 0.015, -0.5 + Math.cos(v) * 0.5);
      lagg(d, 1, g);
    }
  },
  // Nedfarten: ett mörkt hål som sluttar ner åt +x under en ram av
  // stöttor, med rälsen som går ner i det.
  nedfart(d) {
    const hal = new THREE.BoxGeometry(0.85, 0.02, 0.8);
    hal.translate(0.07, 0.01, 0);
    lagg(d, 0, hal);
    for (const z of [-0.18, 0.18]) {
      const skena = new THREE.BoxGeometry(0.9, 0.04, 0.04);
      skena.rotateZ(-0.35);
      skena.translate(0, 0.05, z);
      lagg(d, 1, skena);
    }
    for (const z of [-0.42, 0.42]) {
      const stolpe = new THREE.BoxGeometry(0.08, 0.7, 0.08);
      stolpe.translate(0.42, 0.35, z);
      lagg(d, 2, stolpe);
    }
    const bjalke = new THREE.BoxGeometry(0.1, 0.08, 0.96);
    bjalke.translate(0.42, 0.72, 0);
    lagg(d, 2, bjalke);
  },
  vinsch(d) {
    for (const z of [-0.22, 0.22]) {
      const stolpe = new THREE.BoxGeometry(0.08, 0.42, 0.08);
      stolpe.translate(0, 0.21, z);
      lagg(d, 0, stolpe);
    }
    const trumma = new THREE.CylinderGeometry(0.11, 0.11, 0.38, 10);
    trumma.rotateX(Math.PI / 2);
    trumma.translate(0, 0.36, 0);
    lagg(d, 1, trumma);
    const vev = new THREE.BoxGeometry(0.04, 0.2, 0.04);
    vev.translate(0, 0.3, 0.3);
    lagg(d, 1, vev);
    const handtag = new THREE.BoxGeometry(0.12, 0.04, 0.04);
    handtag.translate(0.05, 0.2, 0.3);
    lagg(d, 0, handtag);
  },
  // Bocken där rälsen slutar vid ändstationen, åt +x.
  bock(d) {
    for (const z of [-0.2, 0.2]) {
      const stolpe = new THREE.BoxGeometry(0.08, 0.36, 0.08);
      stolpe.rotateZ(0.25);
      stolpe.translate(0.38, 0.17, z);
      lagg(d, 0, stolpe);
    }
    const bom = new THREE.BoxGeometry(0.1, 0.1, 0.56);
    bom.translate(0.34, 0.3, 0);
    lagg(d, 1, bom);
  },
  lada(d, s) {
    const n = 1 + Math.floor(s() * 2);
    for (let i = 0; i < n; i++) {
      const b = 0.28 + s() * 0.1;
      const g = new THREE.BoxGeometry(b, b * 0.8, b);
      g.rotateY(s() * 0.6);
      g.translate((s() - 0.5) * 0.3, b * 0.4 + i * b * 0.8, (s() - 0.5) * 0.3);
      lagg(d, i % 2, g);
    }
  },
  verktyg(d, s) {
    for (let i = 0; i < 2; i++) {
      const skaft = new THREE.CylinderGeometry(0.02, 0.02, 0.55, 5);
      skaft.rotateZ(Math.PI / 2);
      skaft.rotateY(s() * 6);
      skaft.translate((s() - 0.5) * 0.3, 0.03, (s() - 0.5) * 0.3);
      lagg(d, 0, skaft);
    }
    const hacka = new THREE.BoxGeometry(0.3, 0.04, 0.05);
    hacka.translate((s() - 0.5) * 0.2, 0.05, (s() - 0.5) * 0.2);
    lagg(d, 1, hacka);
  },
  mogel(d, s) {
    for (let i = 0; i < 5; i++) {
      const g = new THREE.CircleGeometry(0.1 + s() * 0.12, 7);
      g.translate((s() - 0.5) * 0.7, 0.15 + s() * 0.5, -0.12);
      lagg(d, i % 2, g);
    }
  },
  puffboll(d, s) {
    for (let i = 0; i < 3; i++) {
      const r = 0.06 + s() * 0.07;
      const g = new THREE.SphereGeometry(r, 8, 6);
      g.scale(1, 0.85, 1);
      g.translate((s() - 0.5) * 0.5, r * 0.8, (s() - 0.5) * 0.5);
      lagg(d, i === 0 ? 1 : 0, g);
    }
  },
  // Det levande (docs/botten.md): revben ur muren, kött på golvet, senor
  // och blåsor som lyser.
  revben(d, s) {
    for (let i = 0; i < 4; i++) {
      const r = 0.3 + s() * 0.08;
      const g = new THREE.TorusGeometry(r, 0.03, 5, 10, Math.PI * 0.8);
      g.rotateZ(Math.PI * 0.1);
      g.rotateY(Math.PI / 2);
      g.translate(-0.33 + i * 0.22, 0.05, -0.12);
      lagg(d, 0, g);
    }
    const rygg = new THREE.CylinderGeometry(0.05, 0.05, 0.8, 6);
    rygg.rotateZ(Math.PI / 2);
    rygg.translate(0, 0.62, -0.14);
    lagg(d, 1, rygg);
  },
  kott(d, s) {
    for (let i = 0; i < 4; i++) {
      const r = 0.09 + s() * 0.1;
      const g = new THREE.SphereGeometry(r, 8, 6);
      g.scale(1.3, 0.45, 1);
      g.translate((s() - 0.5) * 0.55, r * 0.3, (s() - 0.5) * 0.55);
      lagg(d, i % 2, g);
    }
  },
  sena(d, s) {
    for (let i = 0; i < 5; i++) {
      const h = 0.4 + s() * 0.35;
      const g = new THREE.CylinderGeometry(0.012, 0.02, h, 4);
      g.rotateZ((s() - 0.5) * 0.4);
      g.translate((s() - 0.5) * 0.7, 0.75 - h / 2, -0.1);
      lagg(d, 0, g);
    }
    const fast = new THREE.SphereGeometry(0.09, 6, 5);
    fast.scale(2.6, 0.6, 0.6);
    fast.translate(0, 0.74, -0.12);
    lagg(d, 1, fast);
  },
  varblasa(d, s) {
    const bas = new THREE.SphereGeometry(0.2, 9, 7);
    bas.scale(1.2, 0.9, 0.5);
    bas.translate(0, 0.3, -0.12);
    lagg(d, 0, bas);
    for (let i = 0; i < 3; i++) {
      const r = 0.06 + s() * 0.05;
      const g = new THREE.SphereGeometry(r, 7, 5);
      g.translate((s() - 0.5) * 0.3, 0.2 + s() * 0.25, -0.02);
      lagg(d, 1, g);
    }
  },
  jatterot(d, s) {
    // En rot tjock som en pelare, som kommer ner ur taket och böjer sig in
    // i muren.
    const rot = new THREE.CylinderGeometry(0.1, 0.2, 1.1, 7);
    rot.rotateX(0.35);
    rot.translate(0, 0.5, -0.05);
    lagg(d, 0, rot);
    for (let i = 0; i < 3; i++) {
      const g = new THREE.CylinderGeometry(0.02, 0.05, 0.45, 5);
      g.rotateZ(Math.PI / 2 - 0.4);
      g.rotateY(s() * 6);
      g.translate((s() - 0.5) * 0.3, 0.05, 0.1 + s() * 0.2);
      lagg(d, 0, g);
    }
  },
};

// dekorDelar bygger saken d i chunken med origo (ox, oz) och lägger formerna
// efter färg i delar.
export function dekorDelar(delar: Map<string, THREE.BufferGeometry[]>, d: Dekorvy, ox: number, oz: number): void {
  const bygg = typer[d.t];
  if (!bygg) return;
  const egna: Delar = new Map();
  const x = ox + d.x, z = oz + d.y;
  bygg(egna, slumpFor(x, z));
  const m = new THREE.Matrix4();
  if (d.hog) {
    // Mot muren, med framsidan åt golvet: söder (+z) eller öster (+x).
    const vrid = (d.h ?? SODER) === SODER ? 0 : Math.PI / 2;
    const fram = 0.62;
    const px = (d.h ?? SODER) === SODER ? x + 0.5 : x + fram + 0.5;
    const pz = (d.h ?? SODER) === SODER ? z + fram + 0.5 : z + 0.5;
    m.makeRotationY(vrid).setPosition(px, 0, pz);
  } else {
    m.makeRotationY(((d.v ?? 0) * Math.PI) / 2).setPosition(x + 0.5, 0, z + 0.5);
  }
  for (const [farg, lista] of egna) {
    const k = d.t + ":" + farg;
    const ut = delar.get(k) ?? [];
    for (const g of lista) ut.push(g.applyMatrix4(m));
    delar.set(k, ut);
  }
}

// uppgangFigur är en väg upp i djupet (uppgangar.go, docs/natten.md), på
// rutan (x, z): den gamla trappan i sten som vindlar upp i taket, repet
// som hänger ner i ett schakt med en hink, eller rötterna mot ett hål där
// det dagas. Ett svagt dagsljus faller ner genom den.
// mat ger kartans material för en färg, så att figuren följer sikten.
export function uppgangFigur(
  x: number, z: number, sort: string, sten: THREE.Material,
  farger: { ljus: string; rep: string; hink: string; rot: string }, mat: (farg: string) => THREE.Material,
): THREE.Group {
  const g = new THREE.Group();
  g.position.set(x + 0.5, 0, z + 0.5);
  const lagg = (geo: THREE.BufferGeometry, m: THREE.Material) => {
    const mesh = new THREE.Mesh(geo, m);
    mesh.castShadow = mesh.receiveShadow = true;
    g.add(mesh);
    return mesh;
  };
  const enkel = mat;
  if (sort === "trappan") {
    // Steg i en spiral runt en pelare, upp i mörkret.
    lagg(new THREE.CylinderGeometry(0.08, 0.1, 2.4, 8).translate(0, 1.2, 0), sten);
    for (let i = 0; i < 9; i++) {
      const v = i * 0.75;
      const steg = new THREE.BoxGeometry(0.36, 0.08, 0.2);
      steg.translate(0.24, 0.1 + i * 0.24, 0);
      steg.rotateY(v);
      lagg(steg, sten);
    }
  } else if (sort === "repet") {
    // Ett schakt i taket, repet ner och en hink på golvet.
    lagg(new THREE.CylinderGeometry(0.015, 0.015, 3, 5).translate(0.05, 1.6, 0), enkel(farger.rep));
    const hink = new THREE.CylinderGeometry(0.12, 0.09, 0.18, 10, 1, true);
    hink.translate(0.05, 0.09, 0);
    lagg(hink, enkel(farger.hink));
    lagg(new THREE.TorusGeometry(0.11, 0.008, 4, 12, Math.PI).translate(0.05, 0.18, 0), enkel(farger.rep));
    const ring = new THREE.RingGeometry(0.3, 0.45, 12);
    ring.rotateX(-Math.PI / 2);
    ring.translate(0, 0.01, 0);
    lagg(ring, enkel(farger.hink));
  } else {
    // Rötter som klättrar ihop mot ett hål.
    const rot = enkel(farger.rot);
    for (let i = 0; i < 5; i++) {
      const v = (i / 5) * Math.PI * 2;
      const r = new THREE.CylinderGeometry(0.03, 0.07, 2.2, 6);
      r.translate(0, 1.1, 0);
      r.rotateX(0.32);
      r.rotateY(v);
      r.translate(Math.cos(v) * -0.05, 0, Math.sin(v) * -0.05);
      lagg(r, rot);
    }
  }
  // Dagsljuset, en svag pelare ovanifrån.
  const ljus = new THREE.Mesh(
    new THREE.CylinderGeometry(0.35, 0.55, 6, 16, 1, true),
    new THREE.MeshBasicMaterial({ color: farger.ljus, transparent: true, opacity: 0.1, depthWrite: false, blending: THREE.AdditiveBlending, side: THREE.DoubleSide }),
  );
  ljus.position.y = 3;
  g.add(ljus);
  return g;
}
