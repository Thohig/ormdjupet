// Fönstren (docs/granssnittet.md): delar av sidan som flyter över en yta,
// som spelet fäller ut från en knapp. Man drar dem i huvudet, och ett
// dubbelklick på huvudet ställer tillbaka dem där de började. Var de står
// sparas i webbläsaren. Modulen vet inget om spelet: spelet säger vilka
// fönster som finns och när de är öppna.
//
// Ett fönster som inte har flyttats står nere till höger, ovanför raden
// med knappar (--knappraden i ytan), så att det fälls ut från den.

export type Fonsteropt = {
  id: string;
  el: HTMLElement;
  huvud: HTMLElement; // det man drar i och dubbelklickar på
  bredd: number; // bredden i punkter
  vidAndring?: () => void; // när det har flyttats
};

export type Fonstertexter = { dra: string };

type Lage = { x: number; y: number };

export class Fonstren {
  private fonster = new Map<string, Fonsteropt>();
  private lagen: Record<string, Lage> = {};
  private z = 20;

  constructor(
    private yta: HTMLElement, // där fönstren flyter
    private nyckel: string,
    private texter: () => Fonstertexter,
  ) {
    this.lagen = this.las();
    window.addEventListener("resize", () => this.ordna());
  }

  // lagg gör ett element till ett fönster.
  lagg(o: Fonsteropt) {
    this.fonster.set(o.id, o);
    if (o.el.parentElement !== this.yta) this.yta.append(o.el);
    o.el.classList.add("fonster");
    o.el.dataset.fonster = o.id;
    o.el.style.width = o.bredd + "px";
    o.huvud.classList.add("fonster-huvud");
    o.huvud.addEventListener("pointerdown", (e) => this.borjaDra(o, e));
    o.huvud.addEventListener("dblclick", (e) => {
      if ((e.target as HTMLElement).closest("button, input")) return;
      delete this.lagen[o.id];
      this.spara();
      this.ordna();
      o.vidAndring?.();
    });
    this.ordna();
  }

  // overst lägger fönstret över de andra, när det öppnas.
  overst(id: string) {
    const o = this.fonster.get(id);
    if (o) o.el.style.zIndex = String(++this.z);
  }

  // ordna ställer fönstren där deras läge säger, inom ytan.
  ordna() {
    const yta = this.yta.getBoundingClientRect();
    const tx = this.texter();
    for (const o of this.fonster.values()) {
      const el = o.el;
      if (o.huvud.title !== tx.dra) o.huvud.title = tx.dra;
      const l = this.lagen[o.id];
      if (!l) {
        el.classList.remove("fonster-flyttat");
        el.style.left = el.style.top = "";
        continue;
      }
      // Läget hålls inom ytan, men bara när den syns: en dold yta har
      // inga mått och skulle flytta fönstret till hörnet.
      if (yta.width > 0 && yta.height > 0) {
        l.x = Math.max(0, Math.min(l.x, yta.width - Math.min(o.bredd, yta.width)));
        l.y = Math.max(0, Math.min(l.y, yta.height - 36));
      }
      el.classList.add("fonster-flyttat");
      el.style.left = l.x + "px";
      el.style.top = l.y + "px";
    }
  }

  // borjaDra flyttar fönstret med pekaren.
  private borjaDra(o: Fonsteropt, e: PointerEvent) {
    if ((e.target as HTMLElement).closest("button, input") || e.button > 0) return;
    const start = { x: e.clientX, y: e.clientY };
    const el = o.el;
    let flyttar = false;
    let rel = { x: 0, y: 0 };
    const flytta = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      if (!flyttar) {
        if (Math.abs(ev.clientX - start.x) + Math.abs(ev.clientY - start.y) < 5) return;
        flyttar = true;
        const r = el.getBoundingClientRect();
        rel = { x: start.x - r.left, y: start.y - r.top };
        el.classList.add("fonster-drar");
        this.overst(o.id);
      }
      const y = this.yta.getBoundingClientRect();
      this.lagen[o.id] = {
        x: Math.max(0, Math.min(ev.clientX - y.left - rel.x, y.width - el.offsetWidth)),
        y: Math.max(0, Math.min(ev.clientY - y.top - rel.y, y.height - 36)),
      };
      this.ordna();
    };
    const slapp = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      window.removeEventListener("pointermove", flytta);
      window.removeEventListener("pointerup", slapp);
      window.removeEventListener("pointercancel", slapp);
      if (!flyttar) return;
      el.classList.remove("fonster-drar");
      this.spara();
      o.vidAndring?.();
    };
    window.addEventListener("pointermove", flytta);
    window.addEventListener("pointerup", slapp);
    window.addEventListener("pointercancel", slapp);
  }

  private las(): Record<string, Lage> {
    try {
      const s = JSON.parse(localStorage.getItem(this.nyckel) ?? "");
      if (s && typeof s.lagen === "object") return s.lagen;
    } catch {
      // inget sparat, eller något som inte går att läsa
    }
    return {};
  }

  private spara() {
    try {
      localStorage.setItem(this.nyckel, JSON.stringify({ lagen: this.lagen }));
    } catch {
      // utan lagring står fönstren där de började nästa gång
    }
  }
}
