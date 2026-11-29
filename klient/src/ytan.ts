// Ytan: den tillfälliga ytan som vandrarna går på, ritad platt ovanifrån på
// en canvas (docs/takten.md). Kvällen skickar var vandrarna står efter
// varje takt, med rutan före det senaste steget och takten då det togs.
// Här glider pricken från den rutan till den nya på takterna ett steg tar,
// och kameran följer den egna pricken och glider mjukt efter.
//
// Ytan är tillfällig: djupet kommer i steg 3 och kartan i steg 4.
import { platsfarg } from "./farger";

export type Ytdata = { bredd: number; hojd: number; ingangar: [number, number][] };

export type Vandrarvy = {
  nr: number;
  x: number;
  y: number;
  franX: number;
  franY: number;
  steg: number;
  uppe?: boolean;
  ingang: [number, number];
};

export type Ytlage = {
  ytan: Ytdata;
  vandrare: Vandrarvy[];
  namn: Map<number, string>;
  du: number;
  takt: number;
  taktMs: number;
  takterPerSteg: number;
  pausad: boolean;
};

// kameransTid är tidskonstanten för kamerans efterglidning, i ms.
const kameransTid = 160;
// synligt är ungefär så många rutor som syns tvärs över den kortaste sidan.
const synligt = 13;

export class Ytan {
  private ctx: CanvasRenderingContext2D;
  private lage: Ytlage | null = null;
  private mottagen = 0; // när lage kom, för att räkna takten mellan tillstånden
  private kamera: { x: number; y: number } | null = null;
  private forraBild = 0;
  private ruta = 32; // en rutas sida i punkter
  private igang = false;

  constructor(
    private canvas: HTMLCanvasElement,
    private vidTryck: (x: number, y: number) => void,
  ) {
    this.ctx = canvas.getContext("2d")!;
    canvas.addEventListener("pointerdown", (e) => {
      const r = canvas.getBoundingClientRect();
      const ruta = this.rutaVid(e.clientX - r.left, e.clientY - r.top);
      if (ruta) this.vidTryck(ruta[0], ruta[1]);
    });
  }

  // uppdatera tar emot ett nytt tillstånd.
  uppdatera(lage: Ytlage) {
    this.lage = lage;
    this.mottagen = performance.now();
    if (!this.igang) {
      this.igang = true;
      this.kamera = null;
      requestAnimationFrame((t) => this.bild(t));
    }
  }

  // stanna slutar rita, när sidan lämnar vandringen.
  stanna() {
    this.igang = false;
    this.lage = null;
  }

  // taktNu är takten just nu med bråkdelen sedan tillståndet kom. Den går
  // högst en takt förbi den senaste, så att pricken inte glider för långt
  // när ett tillstånd dröjer, och står still under pausen.
  private taktNu(): number {
    const l = this.lage!;
    if (l.pausad) return l.takt;
    return l.takt + Math.min(1, (performance.now() - this.mottagen) / l.taktMs);
  }

  // var ger var vandraren syns just nu, mellan rutan före steget och efter.
  private var(v: Vandrarvy): [number, number] {
    const l = this.lage!;
    const p = Math.max(0, Math.min(1, (this.taktNu() - v.steg) / l.takterPerSteg));
    return [v.franX + (v.x - v.franX) * p, v.franY + (v.y - v.franY) * p];
  }

  private rutaVid(px: number, py: number): [number, number] | null {
    if (!this.lage || !this.kamera) return null;
    const w = this.canvas.clientWidth;
    const h = this.canvas.clientHeight;
    const x = Math.floor((px - w / 2) / this.ruta + this.kamera.x + 0.5);
    const y = Math.floor((py - h / 2) / this.ruta + this.kamera.y + 0.5);
    const { bredd, hojd } = this.lage.ytan;
    if (x < 0 || y < 0 || x >= bredd || y >= hojd) return null;
    return [x, y];
  }

  private bild(tid: number) {
    if (!this.igang) return;
    requestAnimationFrame((t) => this.bild(t));
    const l = this.lage;
    if (!l) return;
    const dt = this.forraBild ? Math.min(100, tid - this.forraBild) : 0;
    this.forraBild = tid;

    // Storleken följer elementet, i skärmens upplösning.
    const dpr = window.devicePixelRatio || 1;
    const w = this.canvas.clientWidth;
    const h = this.canvas.clientHeight;
    if (this.canvas.width !== Math.round(w * dpr) || this.canvas.height !== Math.round(h * dpr)) {
      this.canvas.width = Math.round(w * dpr);
      this.canvas.height = Math.round(h * dpr);
    }
    this.ruta = Math.max(20, Math.min(56, Math.min(w, h) / synligt));
    const c = this.ctx;
    c.setTransform(dpr, 0, 0, dpr, 0, 0);

    // Kameran glider efter den egna pricken.
    const jag = l.vandrare.find((v) => v.nr === l.du && !v.uppe) ?? l.vandrare.find((v) => !v.uppe);
    if (jag) {
      const [mx, my] = this.var(jag);
      if (!this.kamera) this.kamera = { x: mx, y: my };
      const a = 1 - Math.exp(-dt / kameransTid);
      this.kamera.x += (mx - this.kamera.x) * a;
      this.kamera.y += (my - this.kamera.y) * a;
    } else if (!this.kamera) {
      this.kamera = { x: l.ytan.bredd / 2, y: l.ytan.hojd / 2 };
    }
    const k = this.kamera!;
    const r = this.ruta;
    // skarm ger rutans mitt på skärmen.
    const skarm = (x: number, y: number): [number, number] => [w / 2 + (x - k.x) * r, h / 2 + (y - k.y) * r];

    c.fillStyle = "#0d0b11";
    c.fillRect(0, 0, w, h);

    // Golvet och rutorna, bara de som syns.
    const { bredd, hojd } = l.ytan;
    const x0 = Math.max(0, Math.floor(k.x - w / 2 / r) - 1);
    const x1 = Math.min(bredd - 1, Math.ceil(k.x + w / 2 / r) + 1);
    const y0 = Math.max(0, Math.floor(k.y - h / 2 / r) - 1);
    const y1 = Math.min(hojd - 1, Math.ceil(k.y + h / 2 / r) + 1);
    const [gx, gy] = skarm(-0.5, -0.5);
    c.fillStyle = "#1e1a26";
    c.fillRect(gx, gy, bredd * r, hojd * r);
    c.strokeStyle = "#2a2434";
    c.lineWidth = 1;
    c.beginPath();
    for (let x = x0; x <= x1 + 1; x++) {
      const [sx] = skarm(x - 0.5, 0);
      c.moveTo(sx, Math.max(0, gy));
      c.lineTo(sx, Math.min(h, gy + hojd * r));
    }
    for (let y = y0; y <= y1 + 1; y++) {
      const [, sy] = skarm(0, y - 0.5);
      c.moveTo(Math.max(0, gx), sy);
      c.lineTo(Math.min(w, gx + bredd * r), sy);
    }
    c.stroke();
    // Kanten runt ytan.
    c.strokeStyle = "#6b5a3a";
    c.lineWidth = Math.max(3, r / 6);
    c.strokeRect(gx, gy, bredd * r, hojd * r);

    // Ingångarna: en trappa ner i ägarens färg.
    l.ytan.ingangar.forEach((g, i) => {
      const [sx, sy] = skarm(g[0], g[1]);
      const agare = l.vandrare.find((v) => v.ingang[0] === g[0] && v.ingang[1] === g[1]);
      const farg = platsfarg(agare ? agare.nr : i);
      c.fillStyle = "#0d0b11";
      c.fillRect(sx - r * 0.42, sy - r * 0.42, r * 0.84, r * 0.84);
      c.strokeStyle = farg;
      c.lineWidth = 2;
      for (let s = 0; s < 3; s++) {
        const b = r * (0.36 - s * 0.1);
        c.strokeRect(sx - b, sy - b, b * 2, b * 2);
      }
    });

    // Vandrarna, med den egna överst.
    const ordning = [...l.vandrare].filter((v) => !v.uppe).sort((a, b) => Number(a.nr === l.du) - Number(b.nr === l.du));
    c.textAlign = "center";
    c.textBaseline = "top";
    c.font = `${Math.max(11, Math.round(r * 0.32))}px system-ui, sans-serif`;
    for (const v of ordning) {
      const [vx, vy] = this.var(v);
      const [sx, sy] = skarm(vx, vy);
      c.beginPath();
      c.arc(sx, sy, r * 0.32, 0, Math.PI * 2);
      c.fillStyle = platsfarg(v.nr);
      c.fill();
      if (v.nr === l.du) {
        c.lineWidth = 3;
        c.strokeStyle = "#f0d58e";
        c.stroke();
      }
      const namn = l.namn.get(v.nr) ?? "";
      c.fillStyle = "rgba(233, 227, 214, .9)";
      c.fillText(namn, sx, sy + r * 0.42);
    }
  }
}
