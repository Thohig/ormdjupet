// Dockan (docs/foremalen.md, steg 2): det vandraren har på sig, öppnat med
// P eller knappen. Figuren står i mitten och vrider sig sakta, och
// platserna runt om visar vad som sitter där. Man drar ett föremål från
// ryggsäcken till dockan, eller dubbelklickar på det, för att ta på det, och
// ett klick på en plats tar av det. Platserna är ramar runt figuren, med
// föremålet eller en siluett av det som kan sitta där (docs/kolumnen.md).
// Kvällen avgör allt (dockan.go); sidan skickar bara önskemål.
import * as THREE from "three";
import { t } from "./grund/texter";
import { el } from "./grund/vy";
import { bild } from "./kortbilder";
import { ikon } from "./ikoner";
import * as M from "./modeller";
import type { Foremalvy } from "./ryggsacken";

// Platserna i den ordning de står, med båda händerna sist bland händerna.
const PLATSER = ["huvudet", "halsen", "manteln", "kroppen", "vanster", "hoger", "fingret", "baltet", "fotterna"];

export type Dockvy = { pa: Foremalvy[]; klass: string; farg: string; nere: boolean };

export class Dockan {
  oppet = false;
  private senast = "";
  private figurNyckel = "";
  private renderer: THREE.WebGLRenderer | null = null;
  private scene = new THREE.Scene();
  private kamera = new THREE.PerspectiveCamera(30, 1, 0.1, 20);
  private figur: THREE.Object3D | null = null;
  private igang = false;

  constructor(
    private rot: HTMLElement,
    private platser: HTMLElement,
    private canvas: HTMLCanvasElement | null, // null utan WebGL
    private onska: (o: string) => void,
  ) {
    if (canvas) {
      try {
        this.renderer = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true });
        this.renderer.setPixelRatio(Math.min(2, window.devicePixelRatio));
        this.scene.add(new THREE.HemisphereLight(0xfff0d0, 0x3a2a1a, 2.2));
        const sol = new THREE.DirectionalLight(0xffe0b0, 1.6);
        sol.position.set(2, 4, 3);
        this.scene.add(sol);
        this.kamera.position.set(0, 1.1, 4.2);
        this.kamera.lookAt(0, 0.8, 0);
      } catch {
        this.renderer = null;
        canvas.hidden = true;
      }
    }
  }

  vaxla() {
    if (this.oppet) this.stang();
    else this.oppna();
  }

  oppna() {
    this.oppet = true;
    this.rot.hidden = false;
    document.body.classList.add("dockan-oppen");
    this.senast = "";
    if (!this.igang && this.renderer) {
      this.igang = true;
      requestAnimationFrame((tt) => this.rita(tt));
    }
  }

  stang() {
    this.oppet = false;
    this.rot.hidden = true;
    document.body.classList.remove("dockan-oppen");
  }

  // over är sant när punkten ligger över dockan, för att släppa ett
  // föremål från ryggsäcken där.
  over(x: number, y: number): boolean {
    if (!this.oppet) return false;
    const r = this.rot.getBoundingClientRect();
    return x >= r.left && x <= r.right && y >= r.top && y <= r.bottom;
  }

  uppdatera(v: Dockvy) {
    if (!this.oppet) return;
    const nyckel = JSON.stringify(v);
    if (nyckel === this.senast) return;
    this.senast = nyckel;
    // Figuren byggs om när det den har på sig ändras.
    const fn = v.klass + "|" + v.farg + "|" + v.pa.map((f) => f.typ).sort().join(",");
    if (fn !== this.figurNyckel && this.renderer) {
      this.figurNyckel = fn;
      if (this.figur) this.scene.remove(this.figur);
      this.figur = M.vandrare(v.klass, v.farg, v.pa.map((f) => f.typ).sort()).grupp;
      this.scene.add(this.figur);
    }
    this.platser.replaceChildren(
      ...PLATSER.map((p) => {
        // Ett föremål för båda händerna står vid vänster hand och höger.
        const f = v.pa.find((g) => g.plats === p || (g.plats === "bada" && (p === "vanster" || p === "hoger")));
        // En ram runt figuren: föremålet som det ser ut, eller en svag
        // siluett av det som kan sitta där (docs/kolumnen.md).
        const b = el("button", "dk-plats" + (f ? " har" : ""));
        b.dataset.plats = p;
        b.innerHTML = f ? bild(f.bild, { utanLjus: true }) : ikon("plats_" + p);
        b.title = f ? t("plats_" + p) + ": " + f.namn + ". " + t("ta_av") : t("plats_" + p);
        b.setAttribute("aria-label", f ? t("plats_" + p) + ": " + f.namn : t("plats_" + p));
        b.disabled = !f || !v.nere;
        if (f) b.onclick = () => this.onska("av:" + f.id);
        return b;
      }),
    );
  }

  private rita(tt: number) {
    if (!this.oppet || !this.renderer || !this.canvas) {
      this.igang = false;
      return;
    }
    requestAnimationFrame((t2) => this.rita(t2));
    const w = this.canvas.clientWidth, h = this.canvas.clientHeight;
    if (!w || !h) return;
    const pr = this.renderer.getPixelRatio();
    if (this.canvas.width !== Math.round(w * pr) || this.canvas.height !== Math.round(h * pr)) {
      this.renderer.setSize(w, h, false);
      this.kamera.aspect = w / h;
      this.kamera.updateProjectionMatrix();
    }
    if (this.figur) this.figur.rotation.y = tt / 2400;
    this.renderer.render(this.scene, this.kamera);
  }
}
