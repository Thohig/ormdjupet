// Skalet för Ormdjupet: fliken när spelet kommer som en sida
// (grund/skal.ts). Spelet är för en (docs/ensam.md): skalet visar
// spelarsidan direkt och öppnar inget rum för någon annan.
import "./stil.css";
import vardsidan from "../../data/vardsidan.json";
import { app, relaer } from "./installning";
import { startaSkal } from "./grund/skal";

const t = vardsidan.vardsidan as Record<string, string>;
document.title = t.skal_sidtitel;

startaSkal({
  app,
  relaer,
  wasm: "djupet.wasm",
  forsta: "index.html",
  utanRum: true,
  installningar: "djupet-installningar",
  texter: {
    vaknar: t.skal_vaknar,
    fel: t.skal_fel,
    redan: t.skal_redan,
    stangt: t.skal_stangt,
    igen: t.skal_igen,
  },
  textvag: "/texter/vardsidan.json",
  textnycklar: { vaknar: "skal_vaknar", fel: "skal_fel", redan: "skal_redan", stangt: "skal_stangt", igen: "skal_igen" },
});
