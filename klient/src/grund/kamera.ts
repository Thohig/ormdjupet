// Kameran för en karta snett ovanifrån: ortografisk, och
// den tittar längs diagonalen utan att någonsin vridas. Här finns det som
// inte handlar om spelet: att visa ett område, följa en punkt, zooma med
// hjulet, knapparna eller två fingrar, dra för att flytta, och att trycka
// på en punkt på golvet (y = 0).
import * as THREE from "three";

// FRAN är riktningen från det kameran tittar på till kameran.
export const FRAN = new THREE.Vector3(30, 26, 30).normalize();

const RORELSE = 6; // så många pixlar får ett tryck röra sig och ändå vara ett tryck

export class Kamera {
  readonly cam = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 1000);
  private mitt = new THREE.Vector3();
  private halv = 10; // halva höjden av det som syns, i världens enheter
  private minst = 2;
  private mest = 60;
  private bredd = 1;
  private hojd = 1;
  private pekare = new Map<number, { x: number; y: number }>();
  private start: { x: number; y: number } | null = null;
  private rordes = false;
  private plan = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0);
  private stralen = new THREE.Raycaster();

  // vidAndring anropas när kameran har flyttats eller zoomats, så att
  // kartan kan ritas om. vidTryck får punkten på golvet man tryckte på.
  vidAndring: () => void = () => {};
  vidTryck: (p: THREE.Vector3) => void = () => {};

  constructor(private yta: HTMLElement) {
    yta.style.touchAction = "none";
    yta.addEventListener("pointerdown", (e) => this.ned(e));
    yta.addEventListener("pointermove", (e) => this.flytta(e));
    yta.addEventListener("pointerup", (e) => this.upp(e));
    yta.addEventListener("pointercancel", (e) => this.pekare.delete(e.pointerId));
    yta.addEventListener("wheel", (e) => {
      e.preventDefault();
      this.zooma(Math.exp(e.deltaY * 0.0015));
    }, { passive: false });
  }

  // storlek säger hur stor ytan är i CSS-pixlar.
  storlek(bredd: number, hojd: number): void {
    this.bredd = Math.max(1, bredd);
    this.hojd = Math.max(1, hojd);
    this.uppdatera();
  }

  // granser sätter hur nära och hur långt bort man kan zooma, som halva
  // höjden av det som syns.
  granser(minst: number, mest: number): void {
    this.minst = minst;
    this.mest = mest;
    this.halv = Math.max(minst, Math.min(mest, this.halv));
  }

  // visa ställer kameran så att hela området syns.
  visa(omrade: THREE.Box3): void {
    omrade.getCenter(this.mitt);
    this.placera();
    const vy = this.cam.matrixWorldInverse;
    const lag = new THREE.Box3();
    for (const x of [omrade.min.x, omrade.max.x]) {
      for (const y of [omrade.min.y, omrade.max.y]) {
        for (const z of [omrade.min.z, omrade.max.z]) lag.expandByPoint(new THREE.Vector3(x, y, z).applyMatrix4(vy));
      }
    }
    const asp = this.bredd / this.hojd;
    const h = Math.max(lag.max.y - lag.min.y, (lag.max.x - lag.min.x) / asp) / 2;
    this.halv = Math.max(this.minst, Math.min(this.mest, h * 1.04));
    this.uppdatera();
  }

  // folj ställer punkten mitt i bilden, och zoomen om halv är satt.
  folj(p: THREE.Vector3, halv?: number): void {
    this.mitt.copy(p);
    if (halv !== undefined) this.halv = Math.max(this.minst, Math.min(this.mest, halv));
    this.uppdatera();
  }

  // zooma gör det som syns f gånger så stort (f < 1 går närmare).
  zooma(f: number): void {
    this.halv = Math.max(this.minst, Math.min(this.mest, this.halv * f));
    this.uppdatera();
  }

  // mittpunkt ger punkten mitt i bilden.
  mittpunkt(): THREE.Vector3 {
    return this.mitt.clone();
  }

  // golvpunkt ger punkten på golvet under en punkt på skärmen, eller null.
  golvpunkt(klientX: number, klientY: number): THREE.Vector3 | null {
    const r = this.yta.getBoundingClientRect();
    const ndc = new THREE.Vector2(((klientX - r.left) / r.width) * 2 - 1, -((klientY - r.top) / r.height) * 2 + 1);
    this.stralen.setFromCamera(ndc, this.cam);
    return this.stralen.ray.intersectPlane(this.plan, new THREE.Vector3());
  }

  // skarmpunkt ger var en punkt i världen hamnar på skärmen, i
  // klientkoordinater (för webbläsarprovet).
  skarmpunkt(p: THREE.Vector3): { x: number; y: number } {
    const r = this.yta.getBoundingClientRect();
    const v = p.clone().project(this.cam);
    return { x: r.left + ((v.x + 1) / 2) * r.width, y: r.top + ((1 - v.y) / 2) * r.height };
  }

  private placera(): void {
    this.cam.position.copy(this.mitt).addScaledVector(FRAN, 100);
    this.cam.lookAt(this.mitt);
    this.cam.updateMatrixWorld();
  }

  private uppdatera(): void {
    this.placera();
    const asp = this.bredd / this.hojd;
    Object.assign(this.cam, { left: -this.halv * asp, right: this.halv * asp, top: this.halv, bottom: -this.halv });
    this.cam.updateProjectionMatrix();
    this.vidAndring();
  }

  private ned(e: PointerEvent): void {
    this.yta.setPointerCapture(e.pointerId);
    this.pekare.set(e.pointerId, { x: e.clientX, y: e.clientY });
    if (this.pekare.size === 1) {
      this.start = { x: e.clientX, y: e.clientY };
      this.rordes = false;
    } else {
      this.rordes = true; // två fingrar är aldrig ett tryck
    }
  }

  private flytta(e: PointerEvent): void {
    const forra = this.pekare.get(e.pointerId);
    if (!forra) return;
    const nu = { x: e.clientX, y: e.clientY };
    if (this.pekare.size === 1) {
      if (this.start && Math.hypot(nu.x - this.start.x, nu.y - this.start.y) > RORELSE) this.rordes = true;
      if (this.rordes) {
        // Golvet följer fingret.
        const a = this.golvpunkt(forra.x, forra.y);
        const b = this.golvpunkt(nu.x, nu.y);
        if (a && b) {
          this.mitt.add(a.sub(b));
          this.uppdatera();
        }
      }
    } else if (this.pekare.size === 2) {
      const [annan] = [...this.pekare].filter(([id]) => id !== e.pointerId).map(([, p]) => p);
      const fore = Math.hypot(forra.x - annan.x, forra.y - annan.y);
      const efter = Math.hypot(nu.x - annan.x, nu.y - annan.y);
      if (fore > 0 && efter > 0) this.zooma(fore / efter);
    }
    this.pekare.set(e.pointerId, nu);
  }

  private upp(e: PointerEvent): void {
    const var1 = this.pekare.size === 1;
    this.pekare.delete(e.pointerId);
    if (var1 && !this.rordes) {
      const p = this.golvpunkt(e.clientX, e.clientY);
      if (p) this.vidTryck(p);
    }
    if (this.pekare.size === 0) this.start = null;
  }
}
