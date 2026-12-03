// Inställningarna i pausmenyn (pausmenyn.ts, docs/ljudet.md): hur starkt
// varje sorts ljud är, och det som gäller spelet. De sparas i webbläsaren
// och gäller direkt. Allt ljud på eller av och huvudvolymen sparar grunden
// själv (grund/ljud.ts).

// Ljudgrupp är en sorts ljud med eget reglage.
export type Ljudgrupp = "musik" | "stamning" | "ljuden" | "granssnitt";
export const LJUDGRUPPER: Ljudgrupp[] = ["musik", "stamning", "ljuden", "granssnitt"];

export type Installningar = {
  musik: number;
  stamning: number;
  ljuden: number;
  granssnitt: number;
  steg: boolean; // vandrarens egna steg hörs
  skaka: boolean; // kameran skakar när djupet dånar
  nyaRader: boolean; // journalens nya rader står på kartan
  spelkort: "alla" | "stora" | "inga";
};

const NYCKEL = "djupet-installningar";

function forval(): Installningar {
  const lugn = typeof matchMedia === "function" && matchMedia("(prefers-reduced-motion: reduce)").matches;
  return { musik: 0.6, stamning: 0.7, ljuden: 0.8, granssnitt: 0.5, steg: true, skaka: !lugn, nyaRader: true, spelkort: "alla" };
}

function las(): Installningar {
  const inst = forval();
  try {
    const s = JSON.parse(localStorage.getItem(NYCKEL) ?? "{}");
    for (const k of LJUDGRUPPER) if (typeof s[k] === "number") inst[k] = Math.max(0, Math.min(1, s[k]));
    for (const k of ["steg", "skaka", "nyaRader"] as const) if (typeof s[k] === "boolean") inst[k] = s[k];
    if (["alla", "stora", "inga"].includes(s.spelkort)) inst.spelkort = s.spelkort;
  } catch {
    // inget sparat, eller ingen lagring
  }
  return inst;
}

export const installningar: Installningar = las();
const lyssnare: (() => void)[] = [];

// andra ändrar en inställning, sparar den och säger till dem som lyssnar.
export function andra<K extends keyof Installningar>(namn: K, varde: Installningar[K]): void {
  installningar[namn] = varde;
  try {
    localStorage.setItem(NYCKEL, JSON.stringify(installningar));
  } catch {
    // privat läge: valet gäller bara den här sidan
  }
  for (const f of lyssnare) f();
}

// vidAndring anropar f varje gång en inställning ändras.
export function vidAndring(f: () => void): void {
  lyssnare.push(f);
}
