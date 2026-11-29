// Minnet: det den egna vandraren ser just nu och det den har sett, som
// kvällen skickar (sikt.go, docs/sikten.md). Det man ser kommer som en ram
// med en bit per ruta när det ändras; det man har sett kommer med varje
// chunk och växer sedan med det man ser. Minnet behåller också varje chunk
// sidan har fått under vandringen, så att minikartan och pergamentet
// (docs/pergamentet.md) har allt man har gått igenom. Kartorna läser det
// härifrån.
import type { Chunkvy } from "./platt";

// Siktvy är det man ser (siktvy i sikt.go).
export type Siktvy = { x: number; y: number; b: number; h: number; bitar: string };

// avkoda ger bitarna i en base64-sträng, en per ruta.
function avkoda(s: string, antal: number): Uint8Array {
  const b = atob(s);
  const ut = new Uint8Array(antal);
  for (let i = 0; i < antal; i++) ut[i] = (b.charCodeAt(i >> 3) >> (i & 7)) & 1;
  return ut;
}

export class Minne {
  private sett = new Map<string, Uint8Array>(); // "cx,cy" → en byte per ruta
  private avritat = new Map<string, Uint8Array>(); // det man har ritat av från den andra vid mötena
  private chunkar = new Map<string, Chunkvy>(); // "cx,cy" → chunken
  private versioner = new Map<string, number>(); // "cx,cy" → ökar när chunken eller det man har sett i den ändras
  private ser: Siktvy | null = null;
  private serBitar: Uint8Array = new Uint8Array(0);
  version = 0; // ökar när något ändras, så att kartorna vet när de ska rita om
  n = 32;

  glom() {
    this.sett.clear();
    this.avritat.clear();
    this.chunkar.clear();
    this.versioner.clear();
    this.ser = null;
    this.version++;
  }

  // chunk lägger till det man har sett i en chunk som har kommit.
  chunk(c: Chunkvy, n: number) {
    this.n = n;
    const b = avkoda(c.sett, n * n);
    const k = c.cx + "," + c.cy;
    this.chunkar.set(k, c);
    if (c.avritat) this.avritat.set(k, avkoda(c.avritat, n * n));
    this.versioner.set(k, (this.versioner.get(k) ?? 0) + 1);
    const har = this.sett.get(k);
    if (har) for (let i = 0; i < b.length; i++) har[i] |= b[i];
    else this.sett.set(k, b);
    this.version++;
  }

  // nyttSer tar emot det man ser nu och lägger det till det man har sett.
  nyttSer(s: Siktvy, n: number) {
    this.n = n;
    this.ser = s;
    this.serBitar = avkoda(s.bitar, s.b * s.h);
    for (let i = 0; i < this.serBitar.length; i++) {
      if (!this.serBitar[i]) continue;
      this.markera(s.x + (i % s.b), s.y + Math.floor(i / s.b));
    }
    this.version++;
  }

  private markera(x: number, y: number) {
    const n = this.n;
    const cx = Math.floor(x / n), cy = Math.floor(y / n);
    const k = cx + "," + cy;
    let b = this.sett.get(k);
    if (!b) {
      b = new Uint8Array(n * n);
      this.sett.set(k, b);
    }
    const i = (y - cy * n) * n + (x - cx * n);
    if (b[i]) return;
    b[i] = 1;
    this.versioner.set(k, (this.versioner.get(k) ?? 0) + 1);
  }

  // nyttAvritat tar emot det man har ritat av vid ett möte.
  nyttAvritat(lista: { cx: number; cy: number; bitar: string }[], n: number) {
    for (const a of lista) {
      const k = a.cx + "," + a.cy;
      this.avritat.set(k, avkoda(a.bitar, n * n));
      this.versioner.set(k, (this.versioner.get(k) ?? 0) + 1);
    }
    this.version++;
  }

  // harAvritat är sant när man har ritat av rutan från den andra.
  harAvritat(x: number, y: number): boolean {
    const n = this.n;
    const cx = Math.floor(x / n), cy = Math.floor(y / n);
    const b = this.avritat.get(cx + "," + cy);
    return !!b && b[(y - cy * n) * n + (x - cx * n)] === 1;
  }

  // ruta ger rutan på läget (djupet.go), eller "" när sidan inte har
  // chunken.
  ruta(x: number, y: number): string {
    const n = this.n;
    const cx = Math.floor(x / n), cy = Math.floor(y / n);
    const c = this.chunkar.get(cx + "," + cy);
    return c ? c.rutor[(y - cy * n) * n + (x - cx * n)] : "";
  }

  // chunken ger chunken sidan har fått, om den finns.
  chunken(cx: number, cy: number): Chunkvy | undefined {
    return this.chunkar.get(cx + "," + cy);
  }

  // chunkVersion ökar när chunken eller det man har sett i den ändras, så
  // att pergamentet vet när det ska rita om den.
  chunkVersion(cx: number, cy: number): number {
    return this.versioner.get(cx + "," + cy) ?? 0;
  }

  // allaChunkar ger chunkarna sidan har fått.
  allaChunkar(): IterableIterator<Chunkvy> {
    return this.chunkar.values();
  }

  // serNu är sant när man ser rutan just nu.
  serNu(x: number, y: number): boolean {
    const s = this.ser;
    if (!s) return false;
    const dx = x - s.x, dy = y - s.y;
    return dx >= 0 && dy >= 0 && dx < s.b && dy < s.h && this.serBitar[dy * s.b + dx] === 1;
  }

  // harSett är sant när man har sett rutan någon gång.
  harSett(x: number, y: number): boolean {
    const n = this.n;
    const cx = Math.floor(x / n), cy = Math.floor(y / n);
    const b = this.sett.get(cx + "," + cy);
    return !!b && b[(y - cy * n) * n + (x - cx * n)] === 1;
  }
}
