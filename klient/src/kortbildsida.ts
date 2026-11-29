// Sidan med alla spelkortens motiv (kortbilder.html): varje motiv som ett
// kort med sitt namn, och några nedtonade och överkorsade.
import "./stil.css";
import { byggKort } from "./spelkort";
import { motiv } from "./kortbilder";

const rot = document.getElementById("motiven")!;
for (const m of motiv) {
  rot.append(byggKort({ nr: 0, slag: "", bild: m, rubrik: m }));
}
for (const m of ["pilar", "krypare"]) {
  rot.append(byggKort({ nr: 0, slag: "", bild: m, rubrik: m + " (svag)", svag: true }));
  rot.append(byggKort({ nr: 0, slag: "", bild: m, rubrik: m + " (fallen)", fallen: true }));
}
