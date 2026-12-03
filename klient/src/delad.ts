// Den delade vandringen (docs/botten.md, steg 6): krönikan kopierar en
// länk med fröet och hur vandringen gick, och den som öppnar länken ser
// vandringen i lobbyn och kan gå ner i samma djup.
//
// Länken är spelets adress med vandringen efter #, som
// #fro=123&niva=3&guld=500&hur=uppe&tal=1000&hjarta=1. Spelarsidan ligger
// i skalets ram, så adressen och # läses i fönstret överst när det går.

export type Delad = { fro: number; niva: number; guld: number; hur: string; tal: number; hjarta: boolean };

// overst ger fönstret överst, eller det egna när ramen inte får läsa det.
function overst(): Window {
  try {
    if (window.top && window.top.location.href) return window.top;
  } catch {
    // en annan sida runt ramen
  }
  return window;
}

// lankFor ger länken som delar vandringen.
export function lankFor(d: Delad): string {
  const w = overst();
  const p = new URLSearchParams({
    fro: String(d.fro), niva: String(d.niva), guld: String(d.guld), hur: d.hur, tal: String(d.tal),
  });
  if (d.hjarta) p.set("hjarta", "1");
  return w.location.origin + w.location.pathname + "#" + p.toString();
}

// lasDelad läser en delad vandring ur adressen, eller null.
export function lasDelad(): Delad | null {
  const p = new URLSearchParams(overst().location.hash.slice(1));
  const fro = Number(p.get("fro"));
  if (!Number.isInteger(fro) || fro < 1 || fro > 999999999) return null;
  const tal = (k: string) => Math.max(0, Math.floor(Number(p.get(k)) || 0));
  const hur = p.get("hur") ?? "";
  return {
    fro, niva: Math.max(1, tal("niva")), guld: tal("guld"), hur: ["uppe", "dod", "kvar"].includes(hur) ? hur : "kvar",
    tal: tal("tal"), hjarta: p.get("hjarta") === "1",
  };
}

// glomDelad tar bort vandringen ur adressen, när man har gått ner i den.
export function glomDelad() {
  const w = overst();
  try {
    w.history.replaceState(null, "", w.location.pathname + w.location.search);
  } catch {
    // adressen står kvar
  }
}
