// Sidan med all dekor och inredning (dekorbilder.html): varje sort i
// data/djupet.json på en ruta golv, mot en mur när den är hög, byggd med
// samma kod som kartan (dekor.ts) och ritad med en enda WebGL-yta som
// kopieras till en bild per sort. Vägarna upp kommer sist. En sort som
// dekor.ts inte kan rita får klassen saknas, som webbläsarprovet letar
// efter.
import "./stil.css";
import * as THREE from "three";
import { mergeGeometries } from "three/examples/jsm/utils/BufferGeometryUtils.js";
import djupet from "../../data/djupet.json";
import kartan from "../../data/kartan.json";
import { dekorDelar, uppgangFigur } from "./dekor";

const SIDA = 160;
const DEKOR = kartan.kartan.farger.dekor as Record<string, string[]>;
const UPPGANG = kartan.kartan.farger.uppgang;
const typer = djupet.djupet.dekortyper as Record<string, { hog: boolean }>;

const renderer = new THREE.WebGLRenderer({ antialias: true, preserveDrawingBuffer: true });
renderer.setSize(SIDA, SIDA);
renderer.setPixelRatio(1);
const kamera = new THREE.PerspectiveCamera(35, 1, 0.1, 50);
// Snett ovanifrån från sydost, som kartan.
kamera.position.set(2.6, 2.6, 3.2);
kamera.lookAt(0.5, 0.25, 0.5);

const material = (farg: string) => new THREE.MeshLambertMaterial({ color: farg });
const golv = new THREE.Mesh(new THREE.PlaneGeometry(1, 1).rotateX(-Math.PI / 2).translate(0.5, 0, 0.5), material("#a39887"));
const mur = new THREE.Mesh(new THREE.BoxGeometry(1, 0.55, 1).translate(0.5, 0.275, -0.5), material("#b8ad9c"));

function rita(namn: string, bygg: (s: THREE.Scene) => boolean): void {
  const scen = new THREE.Scene();
  scen.background = new THREE.Color("#1c1922");
  scen.add(new THREE.AmbientLight(0xffffff, 1.2));
  const ljus = new THREE.DirectionalLight(0xffe2b0, 2.2);
  ljus.position.set(3, 5, 4);
  scen.add(ljus, golv.clone());
  const ok = bygg(scen);
  renderer.render(scen, kamera);
  const ruta = document.createElement("figure");
  ruta.className = "dekorbild" + (ok ? "" : " saknas");
  ruta.dataset.typ = namn;
  const bild = new Image(SIDA, SIDA);
  bild.src = renderer.domElement.toDataURL();
  const text = document.createElement("figcaption");
  text.textContent = namn + (ok ? "" : " (saknas)");
  ruta.append(bild, text);
  document.getElementById("dekoren")!.append(ruta);
}

for (const [typ, def] of Object.entries(typer)) {
  rita(typ, (scen) => {
    // Hög dekor står i muren norr om rutan och vetter mot söder, som på
    // kartan; den ritas på rutan med muren bakom.
    const delar = new Map<string, THREE.BufferGeometry[]>();
    dekorDelar(delar, { x: 0, y: def.hog ? -1 : 0, hog: def.hog, h: 0, v: 0, t: typ }, 0, 0);
    if (def.hog) scen.add(mur.clone());
    let ritad = false;
    for (const [k, lista] of delar) {
      const nr = +k.split(":")[1];
      const farger = DEKOR[typ] ?? ["#808080"];
      const g = mergeGeometries(lista);
      if (!g) continue;
      scen.add(new THREE.Mesh(g, material(farger[Math.min(nr, farger.length - 1)])));
      ritad = true;
    }
    return ritad;
  });
}
for (const sort of ["trappan", "repet", "rotterna"]) {
  rita("uppgång: " + sort, (scen) => {
    scen.add(uppgangFigur(0, 0, sort, material("#b8ad9c"), UPPGANG, material));
    return true;
  });
}
