// Kvällen i en Web Worker. Skalet
// (skal.ts) startar den här workern, som kör spelet byggt till
// WebAssembly (grund/wasm).
//
// Webbläsare saktar ner timers i flikar som inte syns, efter en stund till
// en gång i minuten. Rundornas tid och pulsen till sidorna går med timers,
// och i en worker saktas de inte ner på det sättet. Skalet för bara vidare
// meddelanden, och det går lika fort i en dold flik.
//
// Meddelanden från skalet: starta, fraga, anslut, taEmot, kopplaNer.
// Till skalet: redo, fel, stangd, svar, ansluten, skickar, kopplarNer,
// spara (inställningarna), bild (ögonblicksbilden) och puls.

// Det som Go:s wasm_exec.js och spelet lägger i workerns globala objekt.
type Grunden = {
  fraga(metod: string, vag: string, huvud: Record<string, string>, kropp: string, klar: (s: number, t: string, k: string) => void, lokal: boolean): void;
  anslut(id: string, lokal: boolean): boolean;
  taEmot(id: string, text: string): void;
  kopplaNer(id: string): void;
};
type Go = { importObject: WebAssembly.Imports; run(i: WebAssembly.Instance): Promise<void> };
type Global = {
  postMessage(m: unknown): void;
  onmessage: ((ev: MessageEvent) => void) | null;
  Go?: new () => Go;
  Grunden?: Grunden;
  [k: string]: unknown;
};

const g = self as unknown as Global;
const post = (m: unknown) => g.postMessage(m);

// Det som Go anropar (grund/wasm).
g.grundenSkickar = (id: string, text: string) => post({ typ: "skickar", id, text });
g.grundenKopplarNer = (id: string) => post({ typ: "kopplarNer", id });
g.grundenSparar = (bild: string) => post({ typ: "bild", bild });
g.grundenRedo = () => post({ typ: "redo" });
g.grundenStangd = () => post({ typ: "stangd" });
g.grundenFel = (fel: unknown) => post({ typ: "fel", fel: String(fel) });

// Inställningarna sparas i skalets localStorage, som en worker inte har.
// Skalet skickar med det som finns sparat när kvällen startar.
function lagring(sparat: Record<string, string>) {
  const data = { ...sparat };
  return {
    getItem: (k: string) => (Object.prototype.hasOwnProperty.call(data, k) ? data[k] : null),
    setItem: (k: string, v: string) => {
      data[k] = String(v);
      post({ typ: "spara", nyckel: k, varde: String(v) });
    },
  };
}

type Start = {
  lagring: Record<string, string>;
  bas: string;
  wasm: string;
  version: string;
  adress: string;
  bild: string; // ögonblicksbilden att starta från, tom för en ny kväll
};

async function starta(m: Start) {
  try {
    g.GRUNDEN_ADRESS = m.adress;
    g.GRUNDEN_BILD = m.bild || "";
    g.localStorage = lagring(m.lagring);
    const v = "?v=" + encodeURIComponent(m.version);
    // wasm_exec.js kommer från Go och lägger Go i det globala objektet.
    await import(/* @vite-ignore */ new URL("wasm_exec.js" + v, m.bas).href);
    const go = new g.Go!();
    const url = new URL(m.wasm + v, m.bas).href;
    let resultat: WebAssembly.WebAssemblyInstantiatedSource;
    try {
      resultat = await WebAssembly.instantiateStreaming(fetch(url), go.importObject);
    } catch {
      // Servern anger inte application/wasm: läs filen i stället.
      const bytes = await (await fetch(url)).arrayBuffer();
      resultat = await WebAssembly.instantiate(bytes, go.importObject);
    }
    go.run(resultat.instance);
  } catch (err) {
    post({ typ: "fel", fel: String((err as Error)?.message || err) });
  }
}

// Pulsen: skalet säger till sidorna att kvällen lever var gång den kommer.
setInterval(() => post({ typ: "puls" }), 3000);

g.onmessage = (ev: MessageEvent) => {
  const m = ev.data;
  if (!m || typeof m !== "object") return;
  if (m.typ === "starta") {
    starta(m as Start);
    return;
  }
  const k = g.Grunden;
  if (!k) return;
  switch (m.typ) {
    case "fraga":
      k.fraga(m.metod, m.vag, m.huvud || {}, m.kropp || "", (status, typ, kropp) =>
        post({ typ: "svar", id: m.id, status, innehall: typ, kropp }), !!m.lokal);
      break;
    case "anslut":
      post({ typ: "ansluten", id: m.id, ok: !!k.anslut(m.id, !!m.lokal) });
      break;
    case "taEmot":
      k.taEmot(m.id, m.text);
      break;
    case "kopplaNer":
      k.kopplaNer(m.id);
      break;
  }
};
