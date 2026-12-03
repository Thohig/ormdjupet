// Vandrarens ljud som sidan själv hör av tillståndet (docs/ljudet.md):
// stegen efter marken, facklan som knastrar svagare ju mer som har brunnit
// ner, hjärtat som slår när bara ett liv är kvar, och klockan långt bort
// när en tredjedel av natten har gått. Det vandraren gör, som ett hugg
// eller en klunk, säger spelet själv som ljud (vandrare.later i Go).
import type { Ljuden } from "./ljuden";
import { installningar } from "./installningar";
import type { Nattvy, Vandrarvy } from "./platt";

// Lage är det ljuden behöver av vandringen, varje gång den ritas.
export type Ljudlage = {
  jag?: Vandrarvy;
  nere: boolean; // vandraren är nere och lever
  fackla: number; // 0–1
  ruta: (x: number, y: number) => string;
  tema: (x: number, y: number) => string;
  natt?: Nattvy;
};

export class Vandrarljud {
  private steg = -1; // takten för det senaste steget
  private ruta = ""; // "x,y" där vandraren stod
  private nattDel = -1; // hur många tredjedelar av natten som har gått
  private lage: Ljudlage | null = null;
  private nastaKnaster = 0;
  private nastaSlag = 0;

  constructor(private ljuden: Ljuden) {
    window.setInterval(() => this.puls(), 120);
  }

  // glom glömmer vandringen, när en ny börjar.
  glom() {
    this.steg = -1;
    this.ruta = "";
    this.nattDel = -1;
    this.lage = null;
  }

  // uppdatera tar emot vandringen som den ritas.
  uppdatera(l: Ljudlage) {
    this.lage = l;
    const j = l.jag;
    if (!j || !l.nere) return;
    const ruta = j.x + "," + j.y;
    if (this.steg >= 0 && j.steg !== this.steg && ruta !== this.ruta && installningar.steg) {
      this.ljuden.spela(this.stegljud(l, j.x, j.y));
    }
    this.steg = j.steg;
    this.ruta = ruta;
    // Klockan slår när en tredjedel och två tredjedelar av natten har gått.
    if (l.natt) {
      const del = Math.floor((1 - l.natt.kvar) * 3);
      if (this.nattDel >= 0 && del > this.nattDel && del < 3) this.ljuden.spela("klocka", { pan: -0.3, styrka: 0.6 });
      this.nattDel = del;
    }
  }

  // stegljud ger ljudet av ett steg på rutan: vatten, grus i gruvan,
  // något blött i det levande, och annars sten.
  private stegljud(l: Ljudlage, x: number, y: number): string {
    if (l.ruta(x, y) === "~") return "steg_vatten";
    const tema = l.tema(x, y);
    if (tema === "gruvan") return "steg_grus";
    if (tema === "levande") return "steg_blott";
    return "steg_sten";
  }

  // puls spelar det som hörs hela tiden: facklans knaster och hjärtat.
  private puls() {
    const l = this.lage;
    if (!l?.nere || !l.jag || document.hidden) return;
    const nu = performance.now();
    if (l.fackla > 0 && nu >= this.nastaKnaster) {
      this.ljuden.spela("knaster", { styrka: 0.3 + 0.7 * l.fackla });
      this.nastaKnaster = nu + 150 + Math.random() * (900 - 500 * l.fackla);
    }
    if (l.jag.liv === 1 && l.jag.maxLiv > 1 && nu >= this.nastaSlag) {
      this.ljuden.spela("hjartslag");
      this.nastaSlag = nu + 1050;
    }
  }
}
