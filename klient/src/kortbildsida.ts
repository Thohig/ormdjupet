// Sidan med alla spelkortens motiv (kortbilder.html): varje motiv som ett
// kort med sitt namn, och några nedtonade och överkorsade.
import "./stil.css";
import { byggKort } from "./spelkort";
import { motiv } from "./kortbilder";
import { ikon, ikoner, sackbild, sackbilder } from "./ikoner";

const rot = document.getElementById("motiven")!;
for (const m of motiv) {
  rot.append(byggKort({ nr: 0, slag: "", bild: m, rubrik: m }));
}
for (const m of ["pilar", "krypare"]) {
  rot.append(byggKort({ nr: 0, slag: "", bild: m, rubrik: m + " (svag)", svag: true }));
  rot.append(byggKort({ nr: 0, slag: "", bild: m, rubrik: m + " (fallen)", fallen: true }));
}

// Ikonerna, stora och som i kolumnen, med namnet under.
const ik = document.getElementById("ikonerna")!;
for (const namn of ikoner) {
  const fig = document.createElement("figure");
  fig.className = "ikonbild";
  const stor = document.createElement("div");
  stor.className = "ikonbild-stor";
  stor.innerHTML = ikon(namn);
  const knapp = document.createElement("button");
  knapp.className = "ikon";
  knapp.innerHTML = `<span class="ikon-bild">${ikon(namn)}</span>`;
  const gra = document.createElement("button");
  gra.className = "ikon";
  gra.disabled = true;
  gra.innerHTML = `<span class="ikon-bild">${ikon(namn)}</span>`;
  const cap = document.createElement("figcaption");
  cap.textContent = namn;
  fig.append(stor, knapp, gra, cap);
  ik.append(fig);
}

// Det som ligger i den öppna säcken, på lädret.
for (const namn of sackbilder) {
  const fig = document.createElement("figure");
  fig.className = "ikonbild";
  const stor = document.createElement("div");
  stor.className = "ikonbild-stor rs-yta";
  stor.style.height = "120px";
  stor.innerHTML = sackbild(namn);
  const cap = document.createElement("figcaption");
  cap.textContent = "i säcken: " + namn;
  fig.append(stor, cap);
  ik.append(fig);
}
