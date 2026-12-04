// De bästa vandringarna (docs/ensam.md, steg 5): när en vandring är slut
// sparas hur djupt den gick och guldet som bars upp i webbläsaren, och
// lobbyn visar de fem bästa. De som kom upp står först, med det högsta
// talet först (docs/punkterna.md, T2), och sedan de som dog eller blev
// kvar, djupast först (docs/djupet-och-tyngden.md, steg 2).
import { el } from "./grund/vy";

const NYCKEL = "djupet-basta";
const ANTAL = 5;

// tal och hjarta finns från docs/botten.md, steg 6.
export type Vandring = { id: string; niva: number; guld: number; hur: "uppe" | "dod" | "kvar"; tid: number; tal?: number; hjarta?: boolean; vackte?: boolean };

// battre ordnar två vandringar: den bästa först.
function battre(a: Vandring, b: Vandring): number {
  const uppe = (v: Vandring) => (v.hur === "uppe" ? 1 : 0);
  // Talet räknar redan in nivån, guldet och hjärtstenen.
  const tal = uppe(a) && uppe(b) ? (b.tal ?? b.guld) - (a.tal ?? a.guld) : 0;
  return uppe(b) - uppe(a) || tal || b.niva - a.niva || b.guld - a.guld || a.tid - b.tid;
}

// lasBasta läser listan och sorterar den, så att en lista som sparades i
// en äldre ordning visas i den nya.
export function lasBasta(): Vandring[] {
  try {
    const v = JSON.parse(localStorage.getItem(NYCKEL) || "[]");
    return Array.isArray(v) ? v.sort(battre) : [];
  } catch {
    return [];
  }
}

// sparaVandring lägger till vandringen, en gång, och behåller de bästa.
export function sparaVandring(v: Vandring) {
  const alla = lasBasta();
  if (alla.some((a) => a.id === v.id)) return;
  alla.push(v);
  alla.sort(battre);
  try {
    localStorage.setItem(NYCKEL, JSON.stringify(alla.slice(0, ANTAL)));
  } catch {
    // utan lagring sparas inget
  }
}

// visaBasta ritar listan i lobbyn, bara när den har ändrats.
let senast = "";
export function visaBasta(rot: HTMLElement, lista: HTMLElement, t: (key: string, vars?: Record<string, string | number>) => string) {
  const alla = lasBasta();
  const nyckel = JSON.stringify(alla);
  if (nyckel === senast) return;
  senast = nyckel;
  rot.hidden = alla.length === 0;
  lista.replaceChildren(
    ...alla.map((v) => {
      let text = t("basta_rad", { niva: v.niva, guld: v.guld, hur: t("basta_" + v.hur) });
      if (v.hjarta) text += t("basta_hjarta");
      else if (v.vackte) text += t("basta_vackte");
      if (v.tal) text += t("basta_tal", { tal: v.tal });
      return el("li", "", text);
    }),
  );
}
