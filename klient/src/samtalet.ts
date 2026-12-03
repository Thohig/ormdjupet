// Samtalet med en främling (framlingar.go, docs/djupet-lever.md, del B):
// ett fönster mitt nere på kartan med främlingens motiv, namn och det hen
// säger, och valen som knappar. Ett val skickar t:<id>. Knapparna byggs om
// bara när valen ändras, och raden sätts med skriv, så att Safari inte
// släpper ett klick (docs/sallskapet.md).
import { el, skriv } from "./grund/vy";
import { bild } from "./kortbilder";

// Samtalvy är samtalet vandraren har öppnat (samtalvy i framlingar.go).
export type Samtalvy = { namn: string; bild: string; rad: string; val: { id: string; text: string; kan: boolean }[] };

export class Samtalet {
  private nyckel = "";
  private bildNyckel = "";
  private knappar = new Map<string, HTMLButtonElement>();

  constructor(
    private ruta: HTMLElement,
    private motiv: HTMLElement,
    private namn: HTMLElement,
    private rad: HTMLElement,
    private valen: HTMLElement,
    private onska: (o: string) => void,
  ) {}

  get oppet(): boolean {
    return !this.ruta.hidden;
  }

  visa(s: Samtalvy | undefined) {
    this.ruta.hidden = !s;
    if (!s) {
      this.nyckel = "";
      return;
    }
    if (s.bild !== this.bildNyckel) {
      this.bildNyckel = s.bild;
      this.motiv.innerHTML = bild(s.bild);
    }
    skriv(this.namn, s.namn);
    skriv(this.rad, s.rad);
    const nyckel = s.val.map((v) => v.id).join("|");
    if (nyckel !== this.nyckel) {
      this.nyckel = nyckel;
      this.valen.replaceChildren();
      this.knappar.clear();
      for (const v of s.val) {
        const b = el("button", "liten");
        b.onclick = () => this.onska("t:" + v.id);
        this.valen.append(b);
        this.knappar.set(v.id, b);
      }
    }
    for (const v of s.val) {
      const b = this.knappar.get(v.id)!;
      skriv(b, v.text);
      b.disabled = !v.kan;
    }
  }

  // stang går därifrån.
  stang() {
    if (this.oppet) this.onska("t:ga");
  }
}
