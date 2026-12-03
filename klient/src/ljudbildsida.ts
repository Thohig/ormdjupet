// Sidan med alla ljud (ljudbilder.html, docs/ljudet.md): en knapp för
// varje ljud i data/ljuden.json, i sina grupper, så att man kan lyssna och
// ändra recepten utan att spela.
import "./stil.css";
import { Ljuden, ljudnamn } from "./ljuden";
import { LJUDGRUPPER } from "./installningar";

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
