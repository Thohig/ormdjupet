// Sidornas texter. De står i spelets
// datafiler och kommer på kvällens språk från /texter/<sida>.json. HTML:en
// har bara nycklar (data-t="nyckel"), och skripten skriver texter med
// t("nyckel"). Byts språket hämtar sidan nya texter med byttSprak.
import { fraga } from "./natet";

export type Texter = { sprak: string; texter: Record<string, string> };

let ui: Texter = { sprak: "sv", texter: {} };

// t ger texten med nyckeln key, med {namn} och liknande ifyllda från vars.
// En nyckel som saknas syns som [nyckel], så att den märks.
// När {n} är 1 används texten key_en, om den finns, så att det står ”en
// ruta” och inte ”1 rutor”.
export function t(key: string, vars?: Record<string, string | number>): string {
  if (vars && String(vars.n) === "1" && ui.texter[key + "_en"] !== undefined) key += "_en";
  let s = ui.texter[key];
  if (s === undefined) return "[" + key + "]";
  if (vars) for (const [k, v] of Object.entries(vars)) s = s.split("{" + k + "}").join(String(v));
  return s;
}

// laddade är sant när texterna har kommit. Innan dess ritar sidan inget,
// så att inga [nycklar] syns.
let harLaddat = false;
export function laddade(): boolean {
  return harLaddat;
}

export function sprak(): string {
  return ui.sprak;
}

// tillampa fyller i texterna i HTML:en: data-t ger textinnehållet,
// data-t-html innehåll med enkel HTML, och data-t-title, data-t-placeholder
// och data-t-aria attributen title, placeholder och aria-label.
export function tillampa(rot: ParentNode = document): void {
  document.documentElement.lang = ui.sprak;
  rot.querySelectorAll<HTMLElement>("[data-t]").forEach((el) => (el.textContent = t(el.dataset.t!)));
  rot.querySelectorAll<HTMLElement>("[data-t-html]").forEach((el) => (el.innerHTML = t(el.dataset.tHtml!)));
  rot.querySelectorAll<HTMLElement>("[data-t-title]").forEach((el) => (el.title = t(el.dataset.tTitle!)));
  rot.querySelectorAll<HTMLInputElement>("[data-t-placeholder]").forEach((el) => (el.placeholder = t(el.dataset.tPlaceholder!)));
  rot.querySelectorAll<HTMLElement>("[data-t-aria]").forEach((el) => el.setAttribute("aria-label", t(el.dataset.tAria!)));
}

// forval ger sidan texter att visa innan kvällens egna har kommit, till
// exempel för att säga att den letar efter spelledaren.
export function forval(texter: Texter): void {
  ui = texter;
  harLaddat = true;
  tillampa();
}

// laddaTexter hämtar sidans texter och fyller i HTML:en. sida är filen i
// datamappen utan .json, till exempel "spelarsidan".
export async function laddaTexter(sida: string): Promise<boolean> {
  try {
    const r = await fraga("/texter/" + sida + ".json");
    if (!r.ok) return false;
    ui = (await r.json()) as Texter;
    harLaddat = true;
    tillampa();
    return true;
  } catch {
    return false;
  }
}

// byttSprak hämtar texterna igen om kvällens språk inte är det sidan har.
// Svarar true om texterna byttes; då ska sidan rita om det den själv har
// skrivit med t().
let laddar = false;
export async function byttSprak(sida: string, nytt: string | undefined): Promise<boolean> {
  if (!nytt || nytt === ui.sprak || laddar) return false;
  laddar = true;
  try {
    return await laddaTexter(sida);
  } finally {
    laddar = false;
  }
}
