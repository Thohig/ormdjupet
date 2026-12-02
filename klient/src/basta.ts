// De bästa vandringarna (docs/ensam.md, steg 5): när en vandring är slut
// sparas hur djupt den gick och guldet som bars upp i webbläsaren, och
// lobbyn visar de fem bästa: djupast först, och sedan mest guld.
import { el } from "./grund/vy";

const NYCKEL = "djupet-basta";
const ANTAL = 5;

export type Vandring = { id: string; niva: number; guld: number; hur: "uppe" | "dod" | "kvar"; tid: number };

export function lasBasta(): Vandring[] {
  try {
    const v = JSON.parse(localStorage.getItem(NYCKEL) || "[]");
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
}

// sparaVandring lägger till vandringen, en gång, och behåller de bästa.
export function sparaVandring(v: Vandring) {
  const alla = lasBasta();
  if (alla.some((a) => a.id === v.id)) return;
  alla.push(v);
  alla.sort((a, b) => b.niva - a.niva || b.guld - a.guld || a.tid - b.tid);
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
    ...alla.map((v) => el("li", "", t("basta_rad", { niva: v.niva, guld: v.guld, hur: t("basta_" + v.hur) }))),
  );
}
