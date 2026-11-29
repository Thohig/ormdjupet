// Spelarsidan: lobbyn med en prick och ett slumpat namn för var och en av
// de två och knappen Redo. Allt kommer från kvällen som tillstånd
// (lobby.go); sidan ritar bara.
import "./stil.css";
import "./installning";
import spelarsidan from "../../data/spelarsidan.json";
import { oppnaKanal, tillSkalet, type Lage, type Meddelande } from "./grund/natet";
import { byttSprak, forval, laddade, laddaTexter, t } from "./grund/texter";
import { el, type PlatsVy, type Vy } from "./grund/vy";
import { platsfarg } from "./farger";

// Spelvy är Djupets del av tillståndet (spelarvy i lobby.go).
type Spelvy = {
  sprak: string;
  spelledare?: boolean;
  redo: number[];
  minst: number;
  allaRedo?: boolean;
  logg: string[];
};

const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

let vy: Vy | null = null;
let spel: Spelvy | null = null;
let besked = ""; // pagar, full, stangt eller annanflik
let lage: Lage = "ansluter";

// De svenska texterna gäller tills kvällens egna har kommit, så att sidan
// kan säga att den letar efter spelledaren.
forval({ sprak: "sv", texter: spelarsidan.spelarsidan });

// Spelledaren som öppnar sidan utan länk kommer till skalet.
tillSkalet("skal.html");

const kanal = oppnaKanal({
  vidMeddelande: (m: Meddelande) => {
    switch (m.t) {
      case "tillstand":
        vy = m.grund as Vy;
        spel = m.spel as Spelvy;
        if (vy.du >= 0) besked = "";
        byttSprak("spelarsidan", spel.sprak).then((bytt) => bytt && rita());
        rita();
        break;
      case "pagar":
      case "full":
      case "stangt":
      case "annanflik":
        besked = m.t;
        rita();
        break;
    }
  },
  vidLage: (l) => {
    lage = l;
    if (l === "ansluten" && besked !== "stangt") besked = "";
    rita();
  },
});

$("redo").onclick = () => kanal.skicka({ t: "redo" });
$("taTillbaka").onclick = () => {
  besked = "";
  kanal.taTillbaka();
};

// prickar ritar en prick för var och en. fylld säger när pricken är fylld:
// redo i lobbyn.
function prickar(rot: HTMLElement, platser: PlatsVy[], du: number, fylld: (p: PlatsVy) => boolean) {
  rot.replaceChildren(
    ...platser.map((p) => {
      const kort = el("div", "prick");
      kort.style.setProperty("--farg", platsfarg(p.nr));
      kort.classList.toggle("du", p.nr === du);
      kort.classList.toggle("borta", !p.ansluten);
      kort.classList.toggle("fylld", fylld(p));
      const text = el("div");
      text.style.minWidth = "0";
      text.append(el("div", "namn", p.namn));
      const marken: string[] = [];
      if (p.nr === du) marken.push(t("du"));
      if (p.ai) marken.push(t("ai"));
      if (p.spelledare) marken.push(t("spelledare"));
      if (!p.ansluten) marken.push(t("borta"));
      if (fylld(p) && vy?.fas === "lobby") marken.push(t("ar_redo"));
      if (marken.length) text.append(el("div", "marken", marken.join(" · ")));
      kort.append(el("span", "punkt"), text);
      return kort;
    }),
  );
}

function rita() {
  if (!laddade()) return;
  document.title = t("sidans_titel");
  // Lägesraden längst ned.
  const lageText =
    lage === "tappad" ? t("tappade")
    : lage === "letar" ? t("natet_letar")
    : lage === "hittar_inte" ? t("natet_hittar_inte")
    : lage === "ansluter" && vy ? t("ansluter")
    : "";
  $("lage").hidden = !lageText;
  $("lage").textContent = lageText;

  const beskedText = besked ? t(besked === "stangt" ? "stangt" : besked) : "";
  $("besked").hidden = !beskedText;
  $("beskedText").textContent = beskedText;
  $("taTillbaka").hidden = besked !== "annanflik";

  const harPlats = !!vy && vy.du >= 0 && besked !== "annanflik" && besked !== "stangt";
  $("tillVard").hidden = !spel?.spelledare;
  $("lobbyn").hidden = !harPlats || vy!.fas !== "lobby";
  $("loggen").hidden = !spel || spel.logg.length === 0;
  if (spel) $("logg").replaceChildren(...spel.logg.map((r) => el("li", "", r)));
  if (!vy || !spel || !harPlats) return;

  if (vy.fas === "lobby") ritaLobbyn(vy, spel);
}

function ritaLobbyn(v: Vy, s: Spelvy) {
  const redo = new Set(s.redo);
  prickar($("prickar"), v.platser, v.du, (p) => redo.has(p.nr));
  const jagRedo = redo.has(v.du);
  $("redo").textContent = t(jagRedo ? "inte_redo" : "redo");
  $("redo").classList.toggle("andra", jagRedo);
  const har = v.platser.filter((p) => p.ansluten).length;
  const vantar = v.platser.filter((p) => p.ansluten && !redo.has(p.nr)).length;
  let text = "";
  if (s.allaRedo) text = t("alla_redo");
  else if (har < s.minst) text = t("for_fa", { antal: s.minst });
  else if (vantar === 1) text = t("vantar_pa_en");
  else text = t("vantar_pa", { antal: vantar });
  $("redoText").textContent = text;
}

laddaTexter("spelarsidan").then(rita);
