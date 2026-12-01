// Stämningen på värdsidan (docs/stamningen.md): en fackla som fladdrar i
// hörnet och lyser lite på sidan, små facklor som visar var vandrarna är,
// och ljudet av droppar och något som mullrar långt nere. Allt är ritat
// och gjort i kod, utan bilder eller ljudfiler.
import kartan from "../../data/kartan.json";
import { Ljud } from "./grund/ljud";

const FLAMMA = kartan.kartan.farger.flamma;

// fladdra ritar facklan i canvasen och låter den fladdra så länge sidan
// finns. Lågan och skenet rör sig med några långsamma vågor, så att det
// aldrig ser ut att upprepa sig.
export function fladdra(canvas: HTMLCanvasElement): void {
  const g = canvas.getContext("2d");
  if (!g) return;
  const lugn = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const rita = (ms: number) => {
    const t = lugn ? 0 : ms / 1000;
    const w = canvas.clientWidth, h = canvas.clientHeight;
    const dpr = Math.min(2, devicePixelRatio || 1);
    if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(h * dpr);
    }
    g.setTransform(dpr, 0, 0, dpr, 0, 0);
    g.clearRect(0, 0, w, h);
    const flimmer = 0.85 + 0.08 * Math.sin(t * 7.1) + 0.05 * Math.sin(t * 13.3 + 1) + 0.04 * Math.sin(t * 2.3);
    const x = w * 0.5, y = h * 0.58;
    // Skenet runt facklan.
    const sken = g.createRadialGradient(x, y - 10, 0, x, y - 10, w * 0.5 * flimmer);
    sken.addColorStop(0, "rgba(255, 176, 74, 0.28)");
    sken.addColorStop(0.5, "rgba(255, 140, 50, 0.08)");
    sken.addColorStop(1, "rgba(255, 140, 50, 0)");
    g.fillStyle = sken;
    g.fillRect(0, 0, w, h);
    // Skaftet och järnet.
    g.fillStyle = "#4a3220";
    g.fillRect(x - 3, y, 6, h * 0.34);
    g.fillStyle = "#2e2a27";
    g.fillRect(x - 7, y - 2, 14, 6);
    // Lågan: två lager som vajar.
    const laga = (hojd: number, bredd: number, farg: string, fas: number) => {
      const vaj = Math.sin(t * 5.3 + fas) * bredd * 0.35 + Math.sin(t * 9.7 + fas) * bredd * 0.15;
      g.beginPath();
      g.moveTo(x - bredd, y);
      g.quadraticCurveTo(x - bredd * 1.1, y - hojd * 0.5, x + vaj, y - hojd);
      g.quadraticCurveTo(x + bredd * 1.1, y - hojd * 0.5, x + bredd, y);
      g.closePath();
      g.fillStyle = farg;
      g.fill();
    };
    laga(h * 0.3 * flimmer, w * 0.09, FLAMMA, 0);
    laga(h * 0.17 * flimmer, w * 0.05, "#fff0b0", 1.3);
    if (!lugn) requestAnimationFrame(rita);
  };
  requestAnimationFrame(rita);
}

// Facklans läge vid en plats: tänd, osande eller släckt.
export type Facklelage = "tand" | "osar" | "slocknad";

// facklaIkon är en liten fackla som SVG för platsen.
export function facklaIkon(lage: Facklelage): string {
  const skaft = `<rect x="10" y="15" width="4" height="13" rx="1" fill="#5a3e24"/><rect x="7" y="13" width="10" height="3" fill="#2e2a27"/>`;
  let topp = "";
  if (lage === "tand") {
    topp = `<path d="M12 1q5 5 3.5 9q-1.5 3.5 -3.5 3.5q-2 0 -3.5 -3.5q-1.5 -4 3.5 -9z" fill="${FLAMMA}"/><path d="M12 6q2.2 2.8 1.3 5q-0.6 1.6 -1.3 1.6q-0.7 0 -1.3 -1.6q-0.9 -2.2 1.3 -5z" fill="#fff0b0"/>`;
  } else if (lage === "osar") {
    topp = `<path d="M12 12q-3 -3 0 -6q3 -3 0 -5" stroke="#8a8378" stroke-width="1.6" fill="none" opacity="0.8"/><circle cx="12" cy="12.5" r="1.6" fill="#c0602a"/>`;
  } else {
    topp = `<rect x="10" y="11" width="4" height="3" fill="#1c1916"/>`;
  }
  return `<svg viewBox="0 0 24 30" aria-hidden="true">${topp}${skaft}</svg>`;
}

// Djupljud är ljudet på värdsidan: droppar då och då, och sällan ett lågt
// mullrande långt nere. Det startar vid första trycket, som webbläsaren
// kräver, och följer ljudinställningen.
export class Djupljud {
  private ljud = new Ljud();
  private nasta = 0; // när nästa droppe faller, i ljudets klocka
  private mullra = 0; // när nästa mullrande kommer

  constructor() {
    const starta = () => this.ljud.start();
    window.addEventListener("pointerdown", starta);
    window.addEventListener("keydown", starta);
    setInterval(() => this.tick(), 400);
  }

  private tick() {
    const lj = this.ljud;
    if (!lj.igang() || document.hidden) return;
    const nu = lj.nu();
    if (this.nasta === 0) {
      this.nasta = nu + 2;
      this.mullra = nu + 40 + Math.random() * 40;
    }
    if (nu >= this.nasta) {
      // En droppe: en kort ton som faller, och ibland en till strax efter.
      const till = lj.riktning(Math.random() * 1.6 - 0.8, 0.35);
      const hz = 900 + Math.random() * 700;
      lj.glidton("sine", hz, hz * 0.55, nu, 0.12, 0.25, 3000, till);
      if (Math.random() < 0.3) lj.glidton("sine", hz * 1.1, hz * 0.6, nu + 0.18, 0.1, 0.15, 3000, till);
      this.nasta = nu + 3 + Math.random() * 7;
    }
    if (nu >= this.mullra) {
      // Ett lågt mullrande, långt nere, som växer och dör bort.
      lj.brus("lowpass", 90, nu, 4.5, 0.5);
      lj.glidton("sine", 42, 34, nu + 0.3, 4, 0.35, 200);
      this.mullra = nu + 70 + Math.random() * 90;
    }
  }
}
