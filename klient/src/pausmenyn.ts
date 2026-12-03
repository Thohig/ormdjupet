// Pausmenyn (docs/ljudet.md): Esc eller kugghjulet under vandringen öppnar
// den, och takten står still tills man fortsätter. I lobbyn öppnar
// Inställningar samma meny, utan Fortsätt och utan Lämna vandringen. Den
// har reglagen för ljudet, det som gäller spelet, tangenterna, Berätta
// igen och Lämna vandringen. Allt sparas i webbläsaren och gäller direkt
// (installningar.ts).
import { t } from "./grund/texter";
import { skriv } from "./grund/vy";
import type { Ljud } from "./grund/ljud";
import { andra, installningar, LJUDGRUPPER, type Ljudgrupp } from "./installningar";

// Pausens kopplingar till resten av spelarsidan.
export type Pauskopplingar = {
  ljud: Ljud; // allt ljud på eller av, och huvudvolymen
  prov: (grupp: Ljudgrupp | "allt") => void; // ett prov på ljudet efter ett reglage
  pausa: (ja: boolean) => void; // be kvällen att stå still, eller fortsätta
  kameran: () => { namn: string; vald: boolean }[]; // kamerans nivåer
  valjKameran: (namn: string) => void;
  minikartan: () => boolean;
  vaxlaMinikartan: () => void;
  tangenter: () => [string, string][]; // tangenterna och vad de gör
  beratta: () => void;
  lamna: () => void;
  ljudet?: () => void; // anropas när menyn öppnas eller stängs
};

const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

const GRUPPENS_REGLAGE: Record<Ljudgrupp, string> = {
  musik: "pmMusik",
  stamning: "pmStamning",
  ljuden: "pmLjuden",
  granssnitt: "pmGranssnitt",
};

export class Pausmenyn {
  private rot = $("pausmenyn");
  private iVandring = false;
  private tangenterByggda = false;

  constructor(private k: Pauskopplingar) {
    $("pmStang").onclick = () => this.stang();
    $("pmFortsatt").onclick = () => this.stang();
    // Ett klick utanför rutan stänger också menyn.
    this.rot.addEventListener("pointerdown", (e) => {
      if (e.target === this.rot) this.stang();
    });
    const allt = $<HTMLInputElement>("pmAllt");
    allt.oninput = () => {
      k.ljud.sattVolym(Number(allt.value) / 100);
      if (Number(allt.value) > 0 && !k.ljud.pa) {
        k.ljud.sattPa(true);
        $<HTMLInputElement>("pmAv").checked = false;
      }
    };
    allt.onchange = () => k.prov("allt");
    const av = $<HTMLInputElement>("pmAv");
    av.onchange = () => {
      k.ljud.sattPa(!av.checked);
      if (!av.checked) k.prov("allt");
    };
    for (const g of LJUDGRUPPER) {
      const r = $<HTMLInputElement>(GRUPPENS_REGLAGE[g]);
      r.oninput = () => andra(g, Number(r.value) / 100);
      r.onchange = () => k.prov(g);
    }
    const kryss = (id: string, f: (ja: boolean) => void) => {
      const r = $<HTMLInputElement>(id);
      r.onchange = () => f(r.checked);
    };
    kryss("pmSteg", (ja) => andra("steg", ja));
    kryss("pmSkaka", (ja) => andra("skaka", ja));
    kryss("pmNyaRader", (ja) => andra("nyaRader", ja));
    kryss("pmMinikartan", (ja) => {
      if (ja !== k.minikartan()) k.vaxlaMinikartan();
    });
    const kameran = $<HTMLSelectElement>("pmKameran");
    kameran.onchange = () => k.valjKameran(kameran.value);
    const kort = $<HTMLSelectElement>("pmSpelkort");
    kort.onchange = () => andra("spelkort", kort.value as "alla" | "stora" | "inga");
    $("pmBeratta").onclick = () => {
      this.stang();
      k.beratta();
    };
    $("pmLamna").onclick = () => this.fragaLamna(true);
    $("pmLamnaNej").onclick = () => this.fragaLamna(false);
    $("pmLamnaJa").onclick = () => {
      this.fragaLamna(false);
      k.lamna();
      this.stang();
    };
  }

  get oppen(): boolean {
    return !this.rot.hidden;
  }

  // oppna öppnar menyn. Under vandringen står takten still tills den
  // stängs.
  oppna(iVandring: boolean) {
    if (this.oppen) return;
    this.iVandring = iVandring;
    this.rot.classList.toggle("i-lobbyn", !iVandring);
    skriv($("pmRubrik"), t(iVandring ? "paus_rubrik" : "installningar"));
    this.las();
    this.fragaLamna(false);
    this.rot.hidden = false;
    if (iVandring) this.k.pausa(true);
    this.k.ljudet?.();
    (iVandring ? $("pmFortsatt") : $("pmStang")).focus({ preventScroll: true });
  }

  stang() {
    if (!this.oppen) return;
    this.rot.hidden = true;
    if (this.iVandring) this.k.pausa(false);
    this.iVandring = false;
    this.k.ljudet?.();
  }

  // pausar är sant när menyn står öppen under vandringen.
  get pausar(): boolean {
    return this.oppen && this.iVandring;
  }

  // las ställer reglagen efter inställningarna som de är nu.
  private las() {
    const lj = this.k.ljud;
    $<HTMLInputElement>("pmAllt").value = String(Math.round(lj.volym * 100));
    $<HTMLInputElement>("pmAv").checked = !lj.pa;
    for (const g of LJUDGRUPPER) $<HTMLInputElement>(GRUPPENS_REGLAGE[g]).value = String(Math.round(installningar[g] * 100));
    $<HTMLInputElement>("pmSteg").checked = installningar.steg;
    $<HTMLInputElement>("pmSkaka").checked = installningar.skaka;
    $<HTMLInputElement>("pmNyaRader").checked = installningar.nyaRader;
    $<HTMLInputElement>("pmMinikartan").checked = this.k.minikartan();
    $<HTMLSelectElement>("pmSpelkort").value = installningar.spelkort;
    const nivaer = this.k.kameran();
    const kameran = $<HTMLSelectElement>("pmKameran");
    kameran.closest(".pm-reglage")!.querySelector<HTMLElement>("label[for=pmKameran]")!.hidden = !nivaer.length;
    kameran.hidden = !nivaer.length;
    if (kameran.options.length !== nivaer.length) {
      kameran.replaceChildren(
        ...nivaer.map((n) => {
          const o = document.createElement("option");
          o.value = n.namn;
          o.textContent = t(n.namn);
          return o;
        }),
      );
    }
    const vald = nivaer.find((n) => n.vald);
    if (vald) kameran.value = vald.namn;
    if (!this.tangenterByggda) {
      this.tangenterByggda = true;
      $("pmTangentTabell").replaceChildren(
        ...this.k.tangenter().map(([tangent, gor]) => {
          const tr = document.createElement("tr");
          const th = document.createElement("th");
          const td = document.createElement("td");
          th.textContent = tangent;
          td.textContent = gor;
          tr.append(th, td);
          return tr;
        }),
      );
    }
  }

  private fragaLamna(ja: boolean) {
    $("pmLamna").hidden = ja;
    $("pmLamnaFraga").hidden = !ja;
  }
}
