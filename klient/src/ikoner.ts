// Ikonerna för knapparna i kolumnen och i telefonens rad (docs/kolumnen.md).
// Varje ikon är en liten SVG utan text, i samma anda som spelkortens
// motiv (kortbilder.ts), men med linjerna i currentColor, så att den syns
// på de mörka knapparna. Bara lågor, guld och lädret har egna färger.

const LAGA = "#e8a83a";
const LAGA_LJUS = "#fff0b0";
const GULD = "#d9a63a";
const LADER = "#5a3820"; // mörkbrunt läder
const svg = (inner: string) =>
  `<svg viewBox="0 0 100 100" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="6" stroke-linecap="round" stroke-linejoin="round">${inner}</svg>`;

// En låga med mitten i (x, y) och höjden h.
const laga = (x: number, y: number, h: number) =>
  `<path d="M${x} ${y - h}q${h * 0.45} ${h * 0.5} ${h * 0.3} ${h * 0.8}q-${h * 0.3} ${h * 0.35} -${h * 0.6} 0q-${h * 0.15} -${h * 0.4} ${h * 0.3} -${h * 0.8}z" fill="${LAGA}" stroke="none"/>` +
  `<path d="M${x} ${y - h * 0.55}q${h * 0.2} ${h * 0.3} ${h * 0.12} ${h * 0.45}q-${h * 0.12} ${h * 0.15} -${h * 0.24} 0q-${h * 0.06} -${h * 0.2} ${h * 0.12} -${h * 0.45}z" fill="${LAGA_LJUS}" stroke="none"/>`;
// Ett facklskaft från (x, y) neråt, h långt.
const skaft = (x: number, y: number, h: number) => `<path d="M${x} ${y}v${h}"/><path d="M${x - 7} ${y}h14l-3 7h-8z" fill="currentColor"/>`;

// kuggar ger vägen runt ett kugghjul med åtta kuggar, mitt i bilden.
function kuggar(): string {
  const p: string[] = [];
  for (let i = 0; i < 8; i++) {
    for (const [da, r] of [[-0.24, 26], [-0.15, 36], [0.15, 36], [0.24, 26]]) {
      const a = (Math.PI * 2 * i) / 8 + da;
      p.push(`${(50 + r * Math.cos(a)).toFixed(1)} ${(50 + r * Math.sin(a)).toFixed(1)}`);
    }
  }
  return "M" + p.join("L") + "Z";
}

const I: Record<string, string> = {
  // Ta en fackla från väggen: facklan i sitt fäste, och en pil ut.
  ta: `<path d="M20 14v72"/><path d="M20 50h14"/>${skaft(46, 44, 40)}${laga(46, 40, 24)}<path d="M66 60h22M80 52l8 8 -8 8"/>`,
  // Sätta upp en fackla: en pil in mot fästet på muren.
  satt: `<path d="M84 14v72"/><path d="M84 50h-14"/>${skaft(56, 44, 40)}${laga(56, 40, 24)}<path d="M14 60h22M28 52l8 8 -8 8"/>`,
  // Öppna kistan: en kista med locket på glänt och guld i.
  kista: `<path d="M16 50h68v34H16z"/><path d="M16 50l6 -18h56l6 18"/><path d="M44 62h12v10H44z" fill="currentColor"/><circle cx="34" cy="44" r="5" fill="${GULD}" stroke="none"/><circle cx="62" cy="42" r="5" fill="${GULD}" stroke="none"/>`,
  // Tända en ny fackla: en släckt fackla och en gnista.
  tand: `${skaft(42, 42, 46)}<path d="M42 36q-8 -8 0 -16"/><path d="M68 18l4 10 10 4 -10 4 -4 10 -4 -10 -10 -4 10 -4z" fill="${LAGA}" stroke="none"/>`,
  // Lägga en fackla på golvet.
  lagg: `<path d="M12 84h76"/><path d="M24 72l44 -10" /><path d="M66 56l12 -2 2 8 -12 2z" fill="currentColor"/>${laga(84, 58, 18)}`,
  // Gå upp: en trappa och en pil uppåt.
  upp: `<path d="M14 86h18v-16h18v-16h18v-16h18"/><path d="M30 46V14M20 24l10 -10 10 10"/>`,
  // En trappa ner, med en pil ner.
  ner: `<path d="M14 38h18v16h18v16h18v16h18"/><path d="M70 14v32M60 36l10 10 10 -10"/>`,
  // Gruvbanans vagn på en sluttande räls, med en pil ner (docs/vagnen.md).
  vagn: `<path d="M10 40l80 36"/><path d="M24 30h34l-4 18H28z" transform="rotate(24 40 40)"/><circle cx="30" cy="54" r="5"/><circle cx="48" cy="62" r="5"/><path d="M78 16v24M70 32l8 8 8 -8"/>`,
  // Vinschen: en trumma med en vev och kedjan upp.
  vinsch: `<path d="M22 84V44M78 84V44"/><path d="M28 50h44v20H28z"/><path d="M72 60h12v14"/><path d="M50 50V14M42 22l8 -8 8 8"/>`,
  // Ryggsäcken stängd: en lädersäck, hopsnörd i halsen, med snörets
  // ändar och en söm.
  sack: `<path d="M41 36q-27 13 -25 33q2 19 34 19q32 0 34 -19q2 -20 -25 -33z" fill="${LADER}"/>` +
    `<path d="M41 35l-8 -15 10 5 7 -10 7 10 10 -5 -8 15z" fill="${LADER}"/>` +
    `<path d="M38 36q12 5 24 0" stroke-width="5"/><path d="M58 37q6 10 2 18M60 55l-4 5M60 55l4 5" stroke-width="4"/>` +
    `<path d="M26 66q24 12 48 0" stroke-width="3" stroke-dasharray="4 5"/>`,
  // Ryggsäcken öppen: ner i säcken uppifrån, med lädret runt öppningen,
  // vecken, snöret och något som glimmar i mörkret.
  sack_oppen: `<ellipse cx="50" cy="52" rx="42" ry="32" fill="${LADER}"/>` +
    `<ellipse cx="50" cy="53" rx="29" ry="20" fill="#120a05"/>` +
    `<path d="M21 53h-8M79 53h8M50 33v-11M50 73v10M30 38l-7 -7M70 38l7 -7M30 68l-7 7M70 68l7 7" stroke-width="3"/>` +
    `<ellipse cx="50" cy="52" rx="35" ry="25" stroke-width="3" stroke-dasharray="5 4"/>` +
    `<circle cx="44" cy="56" r="5" fill="${GULD}" stroke="none"/><circle cx="56" cy="51" r="3.5" fill="${GULD}" stroke="none" opacity="0.8"/>`,
  // Dockan: en figur med huvud, kropp och armar.
  // Två pratbubblor, för att tala med en främling (framlingar.go).
  tala: `<path d="M14 22h44q6 0 6 6v20q0 6 -6 6H32l-12 10v-10h-6q-6 0 -6 -6V28q0 -6 6 -6z"/><path d="M70 40h12q6 0 6 6v18q0 6 -6 6h-4v10l-10 -10H50q-6 0 -6 -6v-4"/>`,
  docka: `<circle cx="50" cy="22" r="10"/><path d="M50 32v30M30 44h40M50 62l-14 24M50 62l14 24"/><path d="M36 44l-6 18M64 44l6 18"/>`,
  // Pergamentet: en rulle papper med en karta.
  pergament: `<path d="M22 22h50q8 0 8 8v52H30q-8 0 -8 -8z"/><path d="M22 22q-8 0 -8 8v6h8"/><path d="M34 40h14v12h14v14"/><circle cx="62" cy="66" r="4" fill="currentColor"/>`,
  // Journalen: en uppslagen bok med rader.
  journal: `<path d="M50 28q-16 -8 -36 -4v54q20 -4 36 4q16 -8 36 -4V24q-20 -4 -36 4z"/><path d="M50 28v54"/><path d="M22 38q10 -2 20 2M22 50q10 -2 20 2M22 62q10 -2 20 2M58 40q10 -4 20 -2M58 52q10 -4 20 -2" stroke-width="3"/>`,
  // Ställ tillbaka fönstren: en ram med kolumnen och en pil tillbaka.
  stall: `<path d="M14 22h72v56H14z"/><path d="M62 22v56"/><path d="M48 44H26M34 36l-8 8 8 8"/>`,
  // Dockans platser när de är tomma (dockan.ts): en siluett av det som
  // kan sitta där.
  plats_huvudet: `<path d="M26 64q0 -36 24 -36t24 36z"/><path d="M26 64h48"/><path d="M50 28v-8"/><path d="M40 50h20" stroke-width="4"/>`,
  plats_halsen: `<path d="M24 26q26 48 52 0" stroke-width="4" stroke-dasharray="2 6"/><path d="M50 50l9 12 -9 14 -9 -14z"/>`,
  plats_manteln: `<path d="M38 22h24l20 12 4 50H14l4 -50z"/><path d="M38 22q12 10 24 0"/><path d="M50 32v50" stroke-width="3"/>`,
  plats_kroppen: `<path d="M34 20h32l16 14 -8 10 -6 -4v42H32V40l-6 4 -8 -10z"/><path d="M42 20q8 8 16 0"/>`,
  plats_vanster: `<path d="M34 84V48l-10 -12 6 -4 10 8V20q0 -4 4 -4t4 4v22V16q0 -4 4 -4t4 4v26V20q0 -4 4 -4t4 4v24V28q0 -4 4 -4t4 4v32q0 24 -16 24z"/>`,
  plats_hoger: `<g transform="matrix(-1 0 0 1 100 0)"><path d="M34 84V48l-10 -12 6 -4 10 8V20q0 -4 4 -4t4 4v22V16q0 -4 4 -4t4 4v26V20q0 -4 4 -4t4 4v24V28q0 -4 4 -4t4 4v32q0 24 -16 24z"/></g>`,
  plats_fingret: `<circle cx="50" cy="58" r="20"/><path d="M42 32l8 -12 8 12z" fill="currentColor"/>`,
  plats_baltet: `<path d="M10 42h80v16H10z"/><path d="M42 38h18v24H42z"/><path d="M51 50h10"/>`,
  plats_fotterna: `<path d="M30 18h22v44l26 8q8 4 8 12v4H30z"/><path d="M30 74h56"/>`,
  // Kameran närmare och längre bort: ett förstoringsglas med plus och minus.
  narmare: `<circle cx="42" cy="42" r="24"/><path d="M60 60l24 24"/><path d="M30 42h24M42 30v24"/>`,
  langre: `<circle cx="42" cy="42" r="24"/><path d="M60 60l24 24"/><path d="M30 42h24"/>`,
  // Hjälpen: ett frågetecken i en ring.
  // Pausmenyn: ett kugghjul (docs/ljudet.md).
  kugghjul: `<path d="${kuggar()}"/><circle cx="50" cy="50" r="10"/>`,
  hjalp: `<circle cx="50" cy="50" r="36"/><path d="M38 40q0 -12 12 -12q12 0 12 11q0 8 -12 12v8"/><circle cx="50" cy="72" r="4" fill="currentColor" stroke="none"/>`,
};

// ikoner är namnen på alla ikoner, för sidan med motiven.
export const ikoner = Object.keys(I);

// ikon ger ikonens SVG, eller hjälpens om namnet saknas.
export function ikon(namn: string): string {
  return svg(I[namn] ?? I.hjalp);
}

// Det som ligger i den öppna säcken utan att vara föremål (ryggsacken.ts):
// en släckt fackla och guldet i tre storlekar. De har egna färger, eftersom
// de ligger på det mörka lädret.
const mynt = (x: number, y: number) =>
  `<ellipse cx="${x}" cy="${y}" rx="11" ry="6" fill="#b8862a" stroke="#5a3a10" stroke-width="1.5"/><ellipse cx="${x}" cy="${y - 2}" rx="11" ry="6" fill="${GULD}" stroke="#7a5214" stroke-width="1.5"/><path d="M${x - 5} ${y - 3}q5 -3 10 0" stroke="#fff0b0" stroke-width="1.5" fill="none" opacity="0.8"/>`;
const S: Record<string, string> = {
  fackla: `<path d="M22 80L70 32" stroke="#7a4e26" stroke-width="9" stroke-linecap="round"/><path d="M22 80L70 32" stroke="#a06a36" stroke-width="3" stroke-linecap="round" opacity="0.7"/>` +
    `<path d="M62 30l8 -12 14 6 -4 14 -12 4z" fill="#2a1a10" stroke="#120a05" stroke-width="2"/><path d="M66 28l6 -6M72 34l6 -4" stroke="#5a3a20" stroke-width="2"/>` +
    `<path d="M56 46l10 -10" stroke="#4a4844" stroke-width="6" stroke-linecap="round"/>`,
  guld_lite: mynt(42, 64) + mynt(58, 58),
  guld: mynt(32, 72) + mynt(54, 74) + mynt(44, 62) + mynt(64, 60) + mynt(50, 50),
  guld_stor: mynt(22, 80) + mynt(42, 82) + mynt(62, 82) + mynt(80, 78) + mynt(32, 70) + mynt(52, 70) + mynt(70, 68) + mynt(42, 58) + mynt(60, 56) + mynt(50, 44) + mynt(36, 46),
};

// Mynten i en hög, nerifrån och upp, så att en liten hög är några mynt
// på botten och en stor ett berg.
const MYNT: [number, number][] = [
  [42, 82], [62, 82], [52, 72], [22, 80], [80, 78], [32, 70], [70, 68], [42, 60], [60, 58], [50, 48], [36, 48], [64, 46], [50, 36],
];

// myntbild ger en hög av mynt som är större ju mer guld den är.
export function myntbild(n: number): string {
  const k = n <= 1 ? 1 : n < 5 ? 2 : n < 10 ? 3 : n < 20 ? 5 : n < 40 ? 7 : n < 80 ? 9 : n < 150 ? 11 : MYNT.length;
  return `<svg viewBox="0 0 100 100" aria-hidden="true">${MYNT.slice(0, k).map(([x, y]) => mynt(x, y)).join("")}</svg>`;
}

// sackbild ger en bild av det som ligger i säcken.
export function sackbild(namn: string): string {
  return `<svg viewBox="0 0 100 100" aria-hidden="true">${S[namn] ?? S.fackla}</svg>`;
}

// sackbilder är namnen på dem, för sidan med motiven.
export const sackbilder = Object.keys(S);
