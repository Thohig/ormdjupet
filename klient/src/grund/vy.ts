// Grundens del av tillståndet som varje sida får (grund/rundor.go, Vy).
export type PlatsVy = {
  nr: number;
  namn: string;
  ai?: boolean;
  overtagen?: boolean;
  ansluten: boolean;
  valt?: boolean;
  spelledare?: boolean;
};

export type Fas = "lobby" | "omgang" | "slut";

export type Vy = {
  fas: Fas;
  runda?: number;
  kvar?: number; // sekunder kvar av rundan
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
