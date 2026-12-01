// Grundens del av tillståndet som varje sida får (grund/takt.go, Vy).
export type PlatsVy = {
  nr: number;
  namn: string;
  ai?: boolean;
  overtagen?: boolean;
  ansluten: boolean;
  spelledare?: boolean;
};

export type Fas = "lobby" | "omgang" | "slut";

export type Vy = {
  fas: Fas;
  takt?: number; // taktens nummer under vandringen
  taktMs: number; // en takts längd, så att sidan kan glida mellan takterna
  pausad?: boolean;
  du: number; // ens egen plats, -1 utan plats
  platser: PlatsVy[];
};

// el skapar ett element med klass och text.
export function el<K extends keyof HTMLElementTagNameMap>(tagg: K, klass?: string, text?: string): HTMLElementTagNameMap[K] {
  const e = document.createElement(tagg);
  if (klass) e.className = klass;
  if (text !== undefined) e.textContent = text;
  return e;
}

// skriv sätter texten bara när den ändras. En sida som ritas om varje
// takt byter annars textnoden i en knapp mitt i ett klick, och Safari
// släpper då klicket.
export function skriv(e: HTMLElement, text: string): void {
  if (e.textContent !== text) e.textContent = text;
}
