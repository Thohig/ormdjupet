// Fönstren (docs/kolumnen.md): delar av sidan som kan stå fästa i en
// kolumn eller en list, eller flyta fritt i en yta, och som man drar i
// sitt huvud, minimerar och gör större med ett dubbelklick. Var de står
// sparas i webbläsaren. Modulen vet inget om spelet: spelet säger vilka
// fönster som finns, vad de heter och var de börjar.
//
// På en smal skärm (när aktiv() är falsk) flyter inget: fönstren står i
// kolumnen som de står i sidan, och de som är ark glider upp från botten,
// blir större när man drar dem uppåt och stängs när man drar dem neråt.

export type Plats = "kolumnen" | "listen" | "fri";

export type Fonsterlage = {
  plats: Plats;
  ordning: number; // ordningen i kolumnen eller listen
  x: number; // läget i ytan när det flyter
  y: number; // -1 betyder nere till vänster, ovanför botten
  min: boolean;
  stor: boolean;
  forut?: Plats; // var det stod innan det blev stort
};

export type Fonsteropt = {
  id: string;
  el: HTMLElement;
  huvud: HTMLElement; // det man drar i och dubbelklickar på
  bredd: number; // bredden när det flyter, i punkter
  start: Fonsterlage;
  dubbelklick?: HTMLElement; // en yta till som gör det större
  dubbelMinimerar?: boolean; // ett dubbelklick minimerar och visar i stället för att göra större
  ark?: boolean; // ett ark på en smal skärm
  stang?: () => void; // stänger arket när man drar det neråt
  vidAndring?: () => void; // när det har blivit större, mindre eller flyttat
};

export type Fonstertexter = { minimera: string; visa: string; dra: string; delare: string };

type Sparat = { f: Record<string, Fonsterlage>; kolumn?: number; listen?: number };

const KOLUMN_MIN = 220;
const LISTEN_MIN = 90; // lägre än så blir listen borta
const LISTEN_BORT = 30; // släpps den lägre än så är den borta, annars minst LISTEN_MIN

export class Fonstren {
  private drarListen = false; // listen syns medan den dras, också under LISTEN_MIN
  private fonster = new Map<string, Fonsteropt>();
  private lagen: Record<string, Fonsterlage> = {};
  private ursprung = new Map<string, { far: HTMLElement; fore: Node | null }>();
  private kolumn = 0; // 0 för spelets egen bredd
  private listen = 0;
  private z = 20;
  private drar = false;

  constructor(
    private yta: HTMLElement, // där fönstren flyter, och som kolumnen och listen ligger i
    private kolumnen: HTMLElement,
    private listan: HTMLElement,
    private vars: HTMLElement, // där --kolumn och --listen sätts
    private nyckel: string,
    private aktiv: () => boolean,
    private texter: () => Fonstertexter,
  ) {
    const s = this.las();
    this.lagen = s.f;
    this.kolumn = s.kolumn ?? 0;
    this.listen = s.listen ?? 0;
    window.addEventListener("resize", () => this.ordna());
  }

  // lagg gör ett element till ett fönster.
  lagg(o: Fonsteropt) {
    this.fonster.set(o.id, o);
    this.ursprung.set(o.id, { far: o.el.parentElement!, fore: o.el.nextSibling });
    if (!this.lagen[o.id]) this.lagen[o.id] = { ...o.start };
    o.el.classList.add("fonster");
    o.el.dataset.fonster = o.id;
    o.huvud.classList.add("fonster-huvud");
    const min = document.createElement("button");
    min.className = "fonster-min-knapp andra liten";
    min.onclick = (e) => {
      e.stopPropagation();
      this.minimera(o.id, !this.lagen[o.id].min);
    };
    // Före ett kryss som redan står i huvudet.
    o.huvud.insertBefore(min, o.huvud.querySelector("button"));
    o.huvud.addEventListener("pointerdown", (e) => this.borjaDra(o, e));
    const dubbel = (e: MouseEvent) => {
      if ((e.target as HTMLElement).closest("button, input") && e.currentTarget === o.huvud) return;
      if (!this.aktiv()) return;
      if (o.dubbelMinimerar) this.minimera(o.id, !this.lagen[o.id].min);
      else this.expandera(o.id, !this.lagen[o.id].stor);
    };
    o.huvud.addEventListener("dblclick", dubbel);
    o.dubbelklick?.addEventListener("dblclick", (e) => {
      // Ett dubbelklick på något som har en egen betydelse, som ett
      // föremål, gör inte fönstret större.
      if ((e.target as HTMLElement).closest("button, input, [data-egen]")) return;
      if (o.huvud.contains(e.target as Node)) return; // huvudet har redan tagit det
      dubbel(e);
    });
    this.ordna();
  }

  lage(id: string): Fonsterlage | undefined {
    return this.lagen[id];
  }

  // minimera gör fönstret till bara sitt huvud, eller visar det igen.
  minimera(id: string, ja: boolean) {
    const l = this.lagen[id];
    if (!l) return;
    l.min = ja;
    if (ja) this.lamnaStor(id);
    this.spara();
    this.ordna();
    this.fonster.get(id)?.vidAndring?.();
  }

  // expandera gör fönstret ungefär dubbelt så stort; det lossnar då och
  // flyter, och kommer tillbaka dit det stod när det blir mindre igen.
  expandera(id: string, ja: boolean) {
    const l = this.lagen[id], o = this.fonster.get(id);
    if (!l || !o) return;
    if (ja === l.stor) return;
    if (ja) {
      const r = o.el.getBoundingClientRect(), y = this.yta.getBoundingClientRect();
      l.forut = l.plats;
      l.plats = "fri";
      l.stor = true;
      l.min = false;
      // Det växer åt vänster och uppåt om det inte får plats.
      l.x = Math.min(r.left - y.left, y.width - o.bredd * 2 - 8);
      l.y = Math.min(r.top - y.top, y.height - r.height * 2 - 8);
      this.overst(o.el);
    } else {
      this.lamnaStor(id);
    }
    this.spara();
    this.ordna();
    o.vidAndring?.();
  }

  private lamnaStor(id: string) {
    const l = this.lagen[id];
    if (!l.stor) return;
    l.stor = false;
    if (l.forut) l.plats = l.forut;
    l.forut = undefined;
  }

  // stallTillbaka sätter alla fönster och storlekar som de började.
  stallTillbaka() {
    for (const [id, o] of this.fonster) this.lagen[id] = { ...o.start };
    this.kolumn = 0;
    this.listen = 0;
    this.spara();
    this.ordna();
    for (const o of this.fonster.values()) o.vidAndring?.();
  }

  // ordna ställer fönstren där deras läge säger.
  ordna() {
    if (this.drar) return;
    const aktiv = this.aktiv();
    const yta = this.yta.getBoundingClientRect();
    // Kolumnens bredd och listens höjd, inom gränserna: spelfönstret är
    // minst hälften av ytan åt båda hållen.
    const kol = this.kolumn ? Math.round(Math.min(Math.max(this.kolumn, KOLUMN_MIN), yta.width / 2)) : 0;
    const lis = this.listen >= LISTEN_MIN || (this.drarListen && this.listen > 0) ? Math.round(Math.min(this.listen, yta.height / 2)) : 0;
    if (aktiv && kol) this.vars.style.setProperty("--kolumn", kol + "px");
    else this.vars.style.removeProperty("--kolumn");
    if (aktiv && lis) this.vars.style.setProperty("--listen", lis + "px");
    else this.vars.style.removeProperty("--listen");
    this.vars.classList.toggle("med-list", aktiv && lis > 0);

    const ordnade = [...this.fonster.values()].sort((a, b) => this.lagen[a.id].ordning - this.lagen[b.id].ordning);
    for (const o of ordnade) {
      const l = this.lagen[o.id];
      const el = o.el;
      el.classList.toggle("fonster-min", aktiv && l.min);
      el.classList.toggle("fonster-stor", l.stor);
      const knapp = o.huvud.querySelector<HTMLButtonElement>(".fonster-min-knapp")!;
      const tx = this.texter();
      const namn = l.min ? tx.visa : tx.minimera;
      if (knapp.title !== namn) {
        knapp.title = namn;
        knapp.setAttribute("aria-label", namn);
        knapp.textContent = l.min ? "+" : "−";
      }
      if (o.huvud.title !== tx.dra) o.huvud.title = tx.dra;
      if (!aktiv) {
        // Som i sidan: på sin plats, utan läge.
        el.classList.remove("fonster-fri");
        el.style.left = el.style.top = el.style.bottom = el.style.width = el.style.zIndex = "";
        const u = this.ursprung.get(o.id)!;
        if (el.parentElement !== u.far) u.far.insertBefore(el, u.fore && u.fore.parentNode === u.far ? u.fore : null);
        continue;
      }
      const plats = l.plats === "listen" && !lis ? "kolumnen" : l.plats;
      if (plats === "fri") {
        if (el.parentElement !== this.yta) this.yta.append(el);
        el.classList.add("fonster-fri");
        const b = o.bredd * (l.stor ? 2 : 1);
        el.style.width = b + "px";
        // Nere till vänster räknas ut först när både ytan och fönstret
        // syns; till dess står det där ändå, med bottom.
        if (l.y < 0 && yta.height > 0 && el.offsetHeight > 0) l.y = Math.max(0, yta.height - el.offsetHeight - 90);
        // Läget hålls inom ytan, men bara när den syns: en dold yta har
        // inga mått och skulle flytta fönstret till hörnet.
        if (yta.width > 0 && yta.height > 0) {
          l.x = Math.max(0, Math.min(l.x, yta.width - Math.min(b, yta.width)));
          if (l.y >= 0) l.y = Math.max(0, Math.min(l.y, yta.height - 36));
        }
        el.style.left = l.x + "px";
        el.style.top = l.y >= 0 ? l.y + "px" : "";
        el.style.bottom = l.y >= 0 ? "" : "90px";
        if (!el.style.zIndex) el.style.zIndex = String(++this.z);
      } else {
        el.classList.remove("fonster-fri");
        el.style.left = el.style.top = el.style.bottom = el.style.width = el.style.zIndex = "";
        const far = plats === "listen" ? this.listan : this.kolumnen;
        far.append(el); // i ordning, eftersom de går i ordning
      }
    }
  }

  private overst(el: HTMLElement) {
    el.style.zIndex = String(++this.z);
  }

  // borjaDra flyttar fönstret med pekaren, eller på en smal skärm drar
  // arket uppåt eller neråt.
  private borjaDra(o: Fonsteropt, e: PointerEvent) {
    if ((e.target as HTMLElement).closest("button, input") || e.button > 0) return;
    const l = this.lagen[o.id];
    const start = { x: e.clientX, y: e.clientY };
    const el = o.el;
    let flyttar = false;
    let rel = { x: 0, y: 0 };

    if (!this.aktiv()) {
      if (!o.ark) return;
      o.huvud.setPointerCapture(e.pointerId);
      const slut = (ev: PointerEvent) => {
        o.huvud.removeEventListener("pointerup", slut);
        o.huvud.removeEventListener("pointercancel", slut);
        const dy = ev.clientY - start.y;
        if (dy < -40 && !l.stor) l.stor = true;
        else if (dy > 40 && l.stor) l.stor = false;
        else if (dy > 40) o.stang?.();
        else return;
        this.spara();
        this.ordna();
        o.vidAndring?.();
      };
      o.huvud.addEventListener("pointerup", slut);
      o.huvud.addEventListener("pointercancel", slut);
      return;
    }

    const flytta = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      if (!flyttar) {
        if (Math.abs(ev.clientX - start.x) + Math.abs(ev.clientY - start.y) < 5) return;
        flyttar = true;
        this.drar = true;
        const r = el.getBoundingClientRect(), y = this.yta.getBoundingClientRect();
        rel = { x: start.x - r.left, y: start.y - r.top };
        const b = r.width;
        if (el.parentElement !== this.yta) this.yta.append(el);
        el.classList.add("fonster-fri", "fonster-drar");
        el.style.width = b + "px";
        el.style.left = r.left - y.left + "px";
        el.style.top = r.top - y.top + "px";
        el.style.bottom = "";
        this.overst(el);
      }
      const y = this.yta.getBoundingClientRect();
      const x = Math.max(0, Math.min(ev.clientX - y.left - rel.x, y.width - el.offsetWidth));
      const t = Math.max(0, Math.min(ev.clientY - y.top - rel.y, y.height - 36));
      el.style.left = x + "px";
      el.style.top = t + "px";
      this.kolumnen.classList.toggle("fonster-mal", inom(this.kolumnen, ev));
      this.listan.classList.toggle("fonster-mal", !!this.listen && inom(this.listan, ev));
    };
    const slapp = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      window.removeEventListener("pointermove", flytta);
      window.removeEventListener("pointerup", slapp);
      window.removeEventListener("pointercancel", slapp);
      this.kolumnen.classList.remove("fonster-mal");
      this.listan.classList.remove("fonster-mal");
      if (!flyttar) return;
      this.drar = false;
      el.classList.remove("fonster-drar");
      const y = this.yta.getBoundingClientRect();
      if (inom(this.kolumnen, ev) || (this.listen && inom(this.listan, ev))) {
        const plats: Plats = inom(this.kolumnen, ev) ? "kolumnen" : "listen";
        this.fast(o.id, plats, ev);
      } else {
        l.plats = "fri";
        l.forut = undefined;
        l.x = el.offsetLeft;
        l.y = el.offsetTop;
        if (y.width) l.x = Math.max(0, Math.min(l.x, y.width - el.offsetWidth));
      }
      this.spara();
      this.ordna();
      o.vidAndring?.();
    };
    // På hela fönstret: när fönstret flyttas i sidan släpper webbläsaren
    // pekaren det hade fångat.
    window.addEventListener("pointermove", flytta);
    window.addEventListener("pointerup", slapp);
    window.addEventListener("pointercancel", slapp);
  }

  // fast fäster fönstret i kolumnen eller listen, där pekaren släpptes
  // bland de andra som står där.
  private fast(id: string, plats: Plats, ev: PointerEvent) {
    const l = this.lagen[id];
    l.plats = plats;
    l.stor = false;
    l.forut = undefined;
    const far = plats === "listen" ? this.listan : this.kolumnen;
    const andra = [...far.children].filter((c): c is HTMLElement => c instanceof HTMLElement && !!c.dataset.fonster && c.dataset.fonster !== id);
    let i = andra.findIndex((c) => {
      const r = c.getBoundingClientRect();
      return plats === "listen" ? ev.clientX < r.left + r.width / 2 : ev.clientY < r.top + r.height / 2;
    });
    if (i < 0) i = andra.length;
    const ordning = andra.map((c) => c.dataset.fonster!);
    ordning.splice(i, 0, id);
    // Det som står i den andra platsen behåller sin ordning efter dessa.
    ordning.forEach((f, n) => (this.lagen[f].ordning = n));
    for (const [f, lf] of Object.entries(this.lagen)) {
      if (!ordning.includes(f)) lf.ordning = ordning.length + lf.ordning;
    }
  }

  // delare gör ett handtag som ändrar kolumnens bredd (lodrät) eller
  // listens höjd (vågrät). Ett dubbelklick ställer tillbaka den.
  delare(el: HTMLElement, sort: "kolumn" | "listen") {
    el.title = this.texter().delare;
    el.addEventListener("pointerdown", (e) => {
      if (!this.aktiv()) return;
      e.preventDefault();
      el.setPointerCapture(e.pointerId);
      el.classList.add("drar");
      this.drarListen = sort === "listen";
      const flytta = (ev: PointerEvent) => {
        const y = this.yta.getBoundingClientRect();
        if (sort === "kolumn") this.kolumn = Math.max(KOLUMN_MIN, Math.min(y.right - ev.clientX, y.width / 2));
        else this.listen = Math.max(0, Math.min(y.bottom - ev.clientY, y.height / 2));
        this.ordna();
      };
      const slapp = () => {
        el.removeEventListener("pointermove", flytta);
        el.removeEventListener("pointerup", slapp);
        el.removeEventListener("pointercancel", slapp);
        el.classList.remove("drar");
        this.drarListen = false;
        if (this.listen < LISTEN_BORT) this.listen = 0;
        else if (this.listen < LISTEN_MIN) this.listen = LISTEN_MIN;
        this.spara();
        this.ordna();
        for (const o of this.fonster.values()) o.vidAndring?.();
      };
      el.addEventListener("pointermove", flytta);
      el.addEventListener("pointerup", slapp);
      el.addEventListener("pointercancel", slapp);
    });
    el.addEventListener("dblclick", () => {
      if (sort === "kolumn") this.kolumn = 0;
      else this.listen = this.listen ? 0 : 200;
      this.spara();
      this.ordna();
    });
  }

  private las(): Sparat {
    try {
      const s = JSON.parse(localStorage.getItem(this.nyckel) ?? "") as Sparat;
      if (s && typeof s.f === "object") return s;
    } catch {
      // inget sparat, eller något som inte går att läsa
    }
    return { f: {} };
  }

  private spara() {
    try {
      localStorage.setItem(this.nyckel, JSON.stringify({ f: this.lagen, kolumn: this.kolumn, listen: this.listen }));
    } catch {
      // utan lagring står fönstren som de började nästa gång
    }
  }
}

function inom(el: HTMLElement, e: PointerEvent): boolean {
  const r = el.getBoundingClientRect();
  return r.width > 0 && e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom;
}
