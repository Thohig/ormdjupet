// Minikartan (docs/pergamentet.md): ett runt fält nere till höger som visar
// det man har sett runt vandraren, med norr uppåt. Golvet man ser just nu är
// ljust och det man minns mörkare; det okända syns inte. Kistorna, fällorna
// man känner till, den egna ingången och vägarna upp man har sett har små
// märken, den andra syns bara när hen syns, och skenet från hens fackla som
// ett sken vid kanten. Ligger den närmaste vägen upp utanför fältet pekar en
// pil i kanten hem.
import kartan from "../../data/kartan.json";
import { platsfarg } from "./farger";
import { ritaUtlagda } from "./utlagda";
import type { Kartlage } from "./platt";
import { ritaNal } from "./pergamentet";

const M = kartan.kartan.minikartan;
const F = M.farger;

// golv är sant för en ruta man kan stå på.
const golv = (t: string) => t === "." || t === "<" || t === ">" || t === "~";
// oppen är golv, djupt vatten och klyftor, som murarna inte går mot.
const oppen = (t: string) => golv(t) || t === "w" || t === "_";

export class Minikartan {
  private ctx: CanvasRenderingContext2D;
  private lage: Kartlage | null = null;
  private ritad = 0; // när den ritades senast, i ms
  private vantar = 0; // en timer när en ritning väntar
  private hall: [number, number] = [0, -1]; // hållet den egna vandraren gick senast
  private dold = localStorage.getItem("minikartan") === "dold";
  // skala följer fönstrets höjd (docs/granssnittet.md).
  skala = 1;

  constructor(
    private canvas: HTMLCanvasElement,
    vidTryck: () => void,
  ) {
    this.ctx = canvas.getContext("2d")!;
    canvas.addEventListener("pointerdown", (e) => {
      e.stopPropagation();
      vidTryck();
    });
    this.visa();
  }

  // vaxla döljer eller visar minikartan, och kommer ihåg valet (M).
  vaxla() {
    this.dold = !this.dold;
    localStorage.setItem("minikartan", this.dold ? "dold" : "syns");
    this.visa();
    this.rita();
  }

  get syns(): boolean {
    return !this.dold;
  }

  private visa() {
    this.canvas.hidden = this.dold;
  }

  // uppdatera tar emot ett nytt tillstånd och ritar högst tio gånger i
  // sekunden.
  // blinka låter kanten lysa upp en gång, när den som vill gå upp inte står
  // på sin ingång, så att pilen hem syns.
  blinka() {
    this.canvas.classList.remove("blinkar");
    void this.canvas.offsetWidth; // så att animationen börjar om
    this.canvas.classList.add("blinkar");
  }

  uppdatera(lage: Kartlage) {
    this.lage = lage;
    const jag = lage.vandrare.find((v) => v.nr === lage.du);
    if (jag && (jag.x !== jag.franX || jag.y !== jag.franY)) this.hall = [jag.x - jag.franX, jag.y - jag.franY];
    if (this.dold || this.vantar) return;
    const sedan = performance.now() - this.ritad;
    if (sedan >= 100) this.rita();
    else this.vantar = window.setTimeout(() => this.rita(), 100 - sedan);
  }

  // glom glömmer det som ritades, när en ny vandring börjar.
  glom() {
    this.lage = null;
    this.hall = [0, -1];
  }

  rita() {
    clearTimeout(this.vantar);
    this.vantar = 0;
    this.ritad = performance.now();
    const l = this.lage;
    if (!l || this.dold) return;
    const sida = M.storlek * this.skala;
    const dpr = window.devicePixelRatio || 1;
    // Både bredden och höjden: 150 punkter gånger 2 är 300, som är den
    // bredd en canvas har från början (docs/provspelet-2.md).
    const bild = Math.round(sida * dpr);
    if (this.canvas.width !== bild || this.canvas.height !== bild || this.canvas.style.width !== sida + "px") {
      this.canvas.width = this.canvas.height = bild;
      this.canvas.style.width = this.canvas.style.height = sida + "px";
    }
    const c = this.ctx;
    c.setTransform(dpr, 0, 0, dpr, 0, 0);
    c.clearRect(0, 0, sida, sida);
    const jag = l.vandrare.find((v) => v.nr === l.du);
    if (!jag) return;
    const R = M.radie;
    const r = sida / (2 * R + 1); // en rutas sida
    const mitt = sida / 2;
    const skarm = (x: number, y: number): [number, number] => [mitt + (x - jag.x) * r, mitt + (y - jag.y) * r];

    // Fältet är runt.
    c.save();
    c.beginPath();
    c.arc(mitt, mitt, mitt - 1, 0, Math.PI * 2);
    c.fillStyle = F.bakgrund;
    c.globalAlpha = 0.82;
    c.fill();
    c.globalAlpha = 1;
    c.clip();

    const m = l.minne;
    for (let y = jag.y - R; y <= jag.y + R; y++) {
      for (let x = jag.x - R; x <= jag.x + R; x++) {
        const t = m.ruta(x, y);
        if (!t) continue;
        if (!m.harSett(x, y)) continue;
        let f = "";
        if (t === "_") f = F.klyfta;
        else if (t === "~" || t === "w") f = m.serNu(x, y) ? (t === "w" ? F.djupt : F.vatten) : F.minne;
        else if (golv(t)) f = m.serNu(x, y) ? F.golv : F.minne;
        else if (t === "%") f = F.ras;
        else if (t === "=" || t === "+") f = F.galler;
        else if (oppen(m.ruta(x + 1, y)) || oppen(m.ruta(x - 1, y)) || oppen(m.ruta(x, y + 1)) || oppen(m.ruta(x, y - 1))) f = F.mur;
        if (!f) continue;
        const [sx, sy] = skarm(x - 0.5, y - 0.5);
        c.fillStyle = f;
        c.fillRect(sx, sy, r + 0.4, r + 0.4);
      }
    }

    // Kistorna man har sett, fyllda tills de har öppnats.
    const n = l.chunkSida;
    for (let cy = Math.floor((jag.y - R) / n); cy <= Math.floor((jag.y + R) / n); cy++) {
      for (let cx = Math.floor((jag.x - R) / n); cx <= Math.floor((jag.x + R) / n); cx++) {
        // En trappa ner (nivaer.go), som ett svart hål med en ljus kant.
        const mx = cx * n + Math.floor(n / 2), my = cy * n + Math.floor(n / 2);
        if (m.ruta(mx, my) === ">" && m.harSett(mx, my)) {
          const [sx, sy] = skarm(mx, my);
          const b = Math.max(2, r * 0.9);
          c.fillStyle = "#000";
          c.fillRect(sx - b, sy - b, b * 2, b * 2);
          c.strokeStyle = F.uppgang;
          c.lineWidth = 1;
          c.strokeRect(sx - b, sy - b, b * 2, b * 2);
        }
        // Gruvbanans nedfart och ändstationer, som ett svart hål med en
        // brun kant (docs/vagnen.md).
        for (const [bx, by] of m.chunken(cx, cy)?.banor ?? []) {
          const x = cx * n + bx, y = cy * n + by;
          if (!m.harSett(x, y)) continue;
          const [sx, sy] = skarm(x, y);
          const b = Math.max(2, r * 0.9);
          c.fillStyle = "#000";
          c.fillRect(sx - b, sy - b, b * 2, b * 2);
          c.strokeStyle = F.bana;
          c.lineWidth = 1.5;
          c.strokeRect(sx - b, sy - b, b * 2, b * 2);
        }
        // Vägen upp, som en liten trappa i dagsljusets färg.
        const u = m.chunken(cx, cy)?.uppgang;
        if (u && m.harSett(cx * n + u.x, cy * n + u.y)) {
          const [sx, sy] = skarm(cx * n + u.x, cy * n + u.y);
          c.strokeStyle = F.uppgang;
          c.lineWidth = 1.5;
          for (const b of [r * 1.1, r * 0.5]) c.strokeRect(sx - b, sy - b, b * 2, b * 2);
        }
        for (const [kx, ky] of m.chunken(cx, cy)?.kistor ?? []) {
          const x = cx * n + kx, y = cy * n + ky;
          if (!m.harSett(x, y)) continue;
          const [sx, sy] = skarm(x, y);
          const b = Math.max(2, r * 0.8);
          if (l.borta.has(x + "," + y)) {
            c.strokeStyle = F.oppnad;
            c.lineWidth = 1;
            c.strokeRect(sx - b / 2, sy - b / 2, b, b);
          } else {
            c.fillStyle = F.kista;
            c.fillRect(sx - b / 2, sy - b / 2, b, b);
          }
        }
      }
    }

    // Fällorna man känner till.
    c.strokeStyle = F.falla;
    c.lineWidth = 1.5;
    for (const f of l.fallor) {
      const [sx, sy] = skarm(f.x, f.y);
      const b = Math.max(2, r * 0.6);
      c.globalAlpha = f.utlost ? 0.5 : 1;
      c.beginPath();
      c.moveTo(sx - b, sy - b);
      c.lineTo(sx + b, sy + b);
      c.moveTo(sx + b, sy - b);
      c.lineTo(sx - b, sy + b);
      c.stroke();
    }
    c.globalAlpha = 1;
    // Det man har lagt ut (utlagda.ts).
    ritaUtlagda(c, l.bruk, skarm, Math.max(2, r * 0.5), F.kant);

    // Nålarna.
    for (const nl of l.nalar ?? []) {
      const [sx, sy] = skarm(nl.x, nl.y);
      ritaNal(c, sx, sy, nl.typ, true);
    }

    // Den egna ingången.
    const [ix, iy] = jag.ingang;
    const [isx, isy] = skarm(ix, iy);
    c.strokeStyle = platsfarg(jag.nr);
    c.lineWidth = 1.5;
    c.strokeRect(isx - r, isy - r, r * 2, r * 2);

    // Den andra, när hen syns.
    for (const v of l.vandrare) {
      if (v.nr === l.du || v.uppe || v.dod) continue;
      const [sx, sy] = skarm(v.x, v.y);
      c.beginPath();
      c.arc(sx, sy, Math.max(2.5, r * 0.7), 0, Math.PI * 2);
      c.fillStyle = platsfarg(v.nr);
      c.fill();
    }

    // Den egna vandraren, med en pil åt det håll hen gick.
    const v = Math.atan2(this.hall[1], this.hall[0]);
    const b = Math.max(4, r * 1.3);
    c.save();
    c.translate(mitt, mitt);
    c.rotate(v);
    c.beginPath();
    c.moveTo(b, 0);
    c.lineTo(-b * 0.7, b * 0.65);
    c.lineTo(-b * 0.35, 0);
    c.lineTo(-b * 0.7, -b * 0.65);
    c.closePath();
    c.fillStyle = platsfarg(jag.nr);
    c.fill();
    c.strokeStyle = F.kant;
    c.lineWidth = 1;
    c.stroke();
    c.restore();
    c.restore();

    // Kanten, och pilen hem när vägen upp ligger utanför fältet.
    c.beginPath();
    c.arc(mitt, mitt, mitt - 1, 0, Math.PI * 2);
    c.strokeStyle = F.kant;
    c.lineWidth = 1.5;
    c.stroke();
    // Ljusschaktet efter dånet, som en ljus fläck (natten.go).
    const schakt = l.natt?.schakt;
    if (schakt) {
      const [sx, sy] = skarm(schakt[0], schakt[1]);
      if (Math.hypot(sx - mitt, sy - mitt) <= mitt - 8) {
        const g = c.createRadialGradient(sx, sy, 0, sx, sy, Math.max(6, r * 3));
        g.addColorStop(0, F.schakt);
        g.addColorStop(1, "rgba(0, 0, 0, 0)");
        c.fillStyle = g;
        c.fillRect(sx - 30, sy - 30, 60, 60);
      }
    }

    // Pilen pekar mot den närmaste väg upp man har sett (uppgangar.go),
    // och med kompassen en kall pil mot den närmaste trappan ner.
    const pil = (mal: [number, number], farg: string, storlek: number) => {
      const hx = mal[0] - jag.x, hy = mal[1] - jag.y;
      if (jag.uppe || Math.hypot(hx, hy) <= R - 1) return;
      const h = Math.atan2(hy, hx);
      c.save();
      c.translate(mitt + Math.cos(h) * (mitt - 9), mitt + Math.sin(h) * (mitt - 9));
      c.rotate(h);
      c.scale(storlek, storlek);
      c.beginPath();
      c.moveTo(7, 0);
      c.lineTo(-5, 6);
      c.lineTo(-5, -6);
      c.closePath();
      c.fillStyle = farg;
      c.fill();
      c.strokeStyle = "#000";
      c.lineWidth = 1;
      c.stroke();
      c.restore();
    };
    if (l.ner) pil(l.ner, F.kompass, 0.75);
    // Det som sover, när djupet har vaknat och man hör det: en mörk fläck
    // i kanten åt det hållet, eller där det är (docs/hjartstenen.md).
    if (l.sovaren && !jag.uppe) {
      const hx = l.sovaren[0] - jag.x, hy = l.sovaren[1] - jag.y;
      const d = Math.hypot(hx, hy);
      const ut = Math.min(mitt - 10, (d / R) * mitt);
      const fx = mitt + (d > 0 ? (hx / d) * ut : 0), fy = mitt + (d > 0 ? (hy / d) * ut : 0);
      const puls = 0.75 + 0.25 * Math.sin(performance.now() / 300);
      const g = c.createRadialGradient(fx, fy, 0, fx, fy, 16 * puls);
      g.addColorStop(0, F.sovaren);
      g.addColorStop(0.35, F.sovaren + "aa");
      g.addColorStop(1, "rgba(0, 0, 0, 0)");
      c.fillStyle = g;
      c.fillRect(fx - 18, fy - 18, 36, 36);
    }
    pil(l.hem ?? jag.ingang, platsfarg(jag.nr), 1);

    // Det som återstår av natten, som en tunn båge i kanten som krymper
    // medsols mot toppen, utan siffror (docs/natten.md).
    if (l.natt && !jag.uppe) {
      c.beginPath();
      c.arc(mitt, mitt, mitt - 4, -Math.PI / 2, -Math.PI / 2 + Math.max(0, l.natt.kvar) * Math.PI * 2);
      c.strokeStyle = l.natt.danat ? F.natt_sen : F.natt;
      c.lineWidth = 2;
      c.stroke();
    }
  }
}
