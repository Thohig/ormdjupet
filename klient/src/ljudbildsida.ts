// Sidan med alla ljud (ljudbilder.html, docs/ljudet.md): en knapp för
// varje ljud i data/ljuden.json, i sina grupper, och för bäddarna, så att
// man kan lyssna och ändra recepten utan att spela.
import "./stil.css";
import { Ljuden, ljudnamn } from "./ljuden";
import { LJUDGRUPPER } from "./installningar";
import { Badden } from "./badden";
import ljudenData from "../../data/ljuden.json";

const ljuden = new Ljuden();
const rot = document.getElementById("ljuden")!;

// En rad med knappar under en rubrik.
function rad(rubrik: string, knappar: [string, () => void][]) {
  if (!knappar.length) return;
  const h = document.createElement("h2");
  h.textContent = rubrik;
  h.style.marginTop = "20px";
  const div = document.createElement("div");
  div.className = "rad";
  for (const [namn, f] of knappar) {
    const b = document.createElement("button");
    b.className = "andra liten";
    b.textContent = namn;
    b.onclick = () => ljuden.ljud.nar(f);
    div.append(b);
  }
  rot.append(h, div);
}

for (const g of LJUDGRUPPER) {
  rad(g, ljudnamn(g).map((n) => [n, () => ljuden.spela(n, { skala: n === "mullra" ? 4 : 1 })]));
}

// Bäddarna, en i taget, och hur de låter längre ner, när facklan nästan
// har brunnit ut, efter dånet och när djupet har vaknat.
const badden = new Badden(ljuden);
const bas = { nere: true, tema: "", niva: 1, fackla: 1, danat: false, vaknat: false };
let lage = { ...bas };
const badd = (andring: Partial<typeof bas>) => () => {
  lage = { ...lage, ...andring };
  badden.uppdatera(lage);
};
rad("bäddarna", [
  ...Object.keys(ljudenData.ljuden.baddar).map((t): [string, () => void] => [t, badd({ tema: t })]),
  ["nivå 1", badd({ niva: 1 })],
  ["nivå 8", badd({ niva: 8 })],
  ["facklan full", badd({ fackla: 1 })],
  ["facklan nästan slut", badd({ fackla: 0.05 })],
  ["efter dånet", () => badd({ danat: !lage.danat })()],
  ["djupet har vaknat", badd({ vaknat: true })],
  ["tyst", () => {
    lage = { ...bas };
    badden.tyst();
  }],
]);
