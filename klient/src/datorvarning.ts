// Varningen för den som ansluter med en telefon (docs/bara-svenska.md):
// Ormdjupet är gjort för en dator, och det finns ingen mobilversion. På en
// smal skärm eller med en pekskärm utan mus står en rad överst, som man
// kan stänga och spela ändå. Att den är stängd sparas i webbläsaren.
import { el } from "./grund/vy";

const NYCKEL = "djupet-datorvarning";
const telefon = matchMedia("(max-width: 899px), (pointer: coarse)");

// visaDatorvarning lägger raden överst på sidan, med texterna text och
// stang, om skärmen ser ut som en telefon och den inte redan är stängd.
export function visaDatorvarning(text: string, stang: string) {
  try {
    if (localStorage.getItem(NYCKEL)) return;
  } catch {
    // ingen lagring: visa den
  }
  if (!telefon.matches || document.getElementById("datorvarning")) return;
  const rad = el("div", "datorvarning");
  rad.id = "datorvarning";
  rad.setAttribute("role", "status");
  const knapp = el("button", "liten", stang);
  knapp.onclick = () => {
    rad.remove();
    try {
      localStorage.setItem(NYCKEL, "1");
    } catch {
      // ingen lagring
    }
  };
  rad.append(el("span", "", text), knapp);
  document.body.prepend(rad);
}
