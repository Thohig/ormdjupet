// Värdsidan: länken att skicka, vem som har anslutit, inställningarna och
// fröet. Sidan frågar efter läget varje sekund
// (/spelledare/status i vard.go) och gör det spelledaren väljer med
// atgard(). Den visar inget av vandringen, så att spelledaren kan spela med.
import "./stil.css";
import "./installning";
import { atgard, fraga } from "./grund/natet";
import { byttSprak, laddade, laddaTexter, t, tillampa } from "./grund/texter";
import { el, type Fas, type PlatsVy } from "./grund/vy";
import { platsfarg } from "./farger";

type Installningar = { ai: number; franvaro: number; sprak: string };

type Vardvy = {
  fas: Fas;
  allaRedo: boolean;
  minst: number;
  platser: (PlatsVy & { redo?: boolean })[];
  installningar: Installningar;
  fro: { nu: number; nasta: number; max: number };
  adresser: string[];
  stangd: boolean;
  sida: boolean; // kvällen körs i skalet, och spelarna kommer med länken
};

const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

let vy: Vardvy | null = null;
let rorFro = false; // spelledaren skriver i fältet för nästa frö

// Valen under Inför nästa vandring: AI-kamraten av eller på, och sekunderna
// innan AI:n tar över en frånvarande vandrare (franvaroval i
// installningar.go).
function fyllVal() {
  const ai = $<HTMLSelectElement>("ai");
  const valdAI = ai.value;
  ai.replaceChildren(new Option(t("ai_av"), "0"), new Option(t("ai_pa"), "1"));
  ai.value = valdAI || "0";
  const s = $<HTMLSelectElement>("franvaro");
  const vald = s.value;
  s.replaceChildren(
    ...[15, 30, 60, 0].map((n) => new Option(n === 0 ? t("franvaro_0") : t("franvaro_n", { n }), String(n))),
  );
  s.value = vald || "30";
}

function visaFel(text: string) {
  $("vardFel").hidden = !text;
  $("vardFel").textContent = text;
}

// gor skickar en åtgärd och ritar läget som kommer tillbaka.
async function gor(vag: string, kropp?: unknown): Promise<boolean> {
  try {
    const r = await atgard(vag, kropp);
    const svar = await r.json();
    if (!r.ok) {
      visaFel(svar.fel || "");
      return false;
    }
    visaFel("");
    ta(svar as Vardvy);
    return true;
  } catch {
    return false;
  }
}

async function hamta() {
  try {
    const r = await fraga("/spelledare/status");
    if (!r.ok) throw new Error();
    ta((await r.json()) as Vardvy);
    $("lage").hidden = true;
  } catch {
    if (vy?.stangd) return;
    $("lage").hidden = false;
    $("lage").textContent = t("tappade");
  }
}

function ta(ny: Vardvy) {
  const forut = vy;
  vy = ny;
  byttSprak("vardsidan", ny.installningar.sprak).then((bytt) => {
    if (bytt) {
      tillampa();
      fyllVal();
      rita();
    }
  });
  if (!forut || forut.installningar.sprak !== ny.installningar.sprak) fyllVal();
  rita();
}

function inbjudan(): string {
  return t("inbjudan", { adress: vy?.adresser[0] ?? "" });
}

async function kopiera(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    $("kopierat").textContent = t("kopierat");
    setTimeout(() => ($("kopierat").textContent = ""), 2000);
  } catch {
    $("kopierat").textContent = t("inte_kopierat");
    $("adresser").hidden = false;
  }
}

$("kopieraInbjudan").onclick = () => kopiera(inbjudan());
$("kopieraAdressen").onclick = () => kopiera(vy?.adresser[0] ?? "");
$("visaAdressen").onclick = () => {
  $("adresser").hidden = !$("adresser").hidden;
  rita();
};

async function sparaInstallningar() {
  const ny: Installningar = {
    ai: Number($<HTMLSelectElement>("ai").value),
    franvaro: Number($<HTMLSelectElement>("franvaro").value),
    sprak: $<HTMLSelectElement>("sprak").value,
  };
  if (await gor("/spelledare/installningar", ny)) {
    $("sparat").textContent = t("sparat");
    setTimeout(() => ($("sparat").textContent = ""), 2000);
  }
}
for (const id of ["ai", "franvaro", "sprak"]) $(id).onchange = sparaInstallningar;

const froFalt = $<HTMLInputElement>("frotNasta");
froFalt.onfocus = () => (rorFro = true);
froFalt.onblur = () => (rorFro = false);
const anvandFro = () => gor("/spelledare/fro", { fro: Number(froFalt.value) || -1 }).then(() => froFalt.blur());
$("anvandFro").onclick = anvandFro;
froFalt.onkeydown = (e) => e.key === "Enter" && anvandFro();
$("slumpaFro").onclick = () => gor("/spelledare/fro", { fro: 0 });

$("stang").onclick = async () => {
  if (!confirm(t("stang_fraga"))) return;
  try {
    await atgard("/spelledare/stang");
  } catch {
    // servern stänger
  }
  if (vy) vy.stangd = true;
  document.body.replaceChildren(el("main", "", t("stangd")));
};

function rita() {
  if (!laddade()) return;
  if (!vy) return;
  const v = vy;
  document.title = t("sidtitel");

  // Raden: fasen och vem som är här.
  const fas = t("rad_lobby");
  const manniskor = v.platser.filter((p) => !p.ai && p.ansluten).length;
  const ai = v.platser.filter((p) => p.ai).length;
  const delar = [fas, t(manniskor === 1 ? "rad_har_manniska" : "rad_har_manniskor", { antal: manniskor, ai })];
  if (v.fas === "lobby" && v.allaRedo) delar.push(t("rad_alla_redo"));
  const borta = v.platser.filter((p) => !p.ai && !p.ansluten).map((p) => p.namn);
  if (borta.length) delar.push(t("rad_borta", { namn: borta.join(", ") }));
  $("radText").textContent = delar.join(" · ");

  // Med länken säger sidan att fliken ska hållas öppen, och råden gäller
  // länken i stället för wifi.
  $("sidaFlik").hidden = !v.sida;
  $("bjudInText").textContent = t(v.sida ? "bjud_in_lanken" : "bjud_in_lokalt");
  $("kommerInteInText").innerHTML = t(v.sida ? "kommer_inte_in_lanken" : "kommer_inte_in_lokalt");

  // Bjud in.
  $("adresser").replaceChildren(...v.adresser.map((a) => el("div", "", a)));
  $("visaAdressen").textContent = t($("adresser").hidden ? "visa_adressen" : "dolj_adressen");

  // Vid dörren.
  $("ingen").hidden = v.platser.length > 0;
  $("platser").replaceChildren(
    ...v.platser.map((p) => {
      const li = el("li");
      li.style.setProperty("--farg", platsfarg(p.nr));
      li.append(el("span", "punkt"), el("span", "", p.namn));
      let status: string;
      if (p.ai) status = t("status_ai");
      else if (!p.ansluten) status = t("status_borta");
      else status = t(p.redo ? "status_redo" : "status_vantar");
      if (p.spelledare) status = (status ? status + " · " : "") + t("status_spelledare");
      li.append(el("span", "status", status));
      return li;
    }),
  );

  // Inför nästa vandring.
  const inst = v.installningar;
  if (document.activeElement?.tagName !== "SELECT") {
    $<HTMLSelectElement>("ai").value = String(inst.ai);
    $<HTMLSelectElement>("franvaro").value = String(inst.franvaro);
    $<HTMLSelectElement>("sprak").value = inst.sprak;
  }

  // Fröet.
  $("frotNu").hidden = !v.fro.nu || v.fas === "lobby";
  $("frotNu").textContent = t("frot_nu") + ": " + v.fro.nu;
  if (!rorFro) froFalt.value = String(v.fro.nasta);
}

laddaTexter("vardsidan").then(() => {
  fyllVal();
  hamta();
  setInterval(hamta, 1000);
});
