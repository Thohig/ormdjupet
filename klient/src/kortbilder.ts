// Spelkortens motiv (docs/spelkorten.md). Varje motiv är en liten SVG:
// några få former i jordfärger på pergament, utan text, så att bilderna är
// desamma på båda språken. Kvällen säger motivet (bild i data/ eller id:t);
// ett motiv som saknas ritas som facklan. Motiven som finns står också i
// data/spelkort.json, och kontrollen jämför dem (verktyg/nycklar.mjs).

const f = (n: number) => n.toFixed(1);
// Färgerna på pergamentet.
const BLAECK = "#2a1e12";
const BRUN = "#6b4a24";
const STEN = "#8a7f6e";
const MORK_STEN = "#5f564a";
const JARN = "#4a4844";
const GULD = "#d9a63a";
const GRON = "#5b6b34";
const ROD = "#8a2a18";
const svg = (inner: string) => `<svg viewBox="0 0 100 100" aria-hidden="true">${inner}</svg>`;

// En vägg av stenar i bakgrunden, svag så att motivet syns.
const vagg = (y0 = 6, y1 = 94) => {
  let s = "";
  for (let y = y0, rad = 0; y < y1; y += 14, rad++) {
    for (let x = rad % 2 ? -8 : 6; x < 94; x += 28) {
      s += `<rect x="${Math.max(6, x)}" y="${y}" width="${Math.min(26, 94 - Math.max(6, x))}" height="12" rx="2" fill="${STEN}" opacity="0.18"/>`;
    }
  }
  return s;
};
// Ett golv i perspektiv, som en ljus fläck.
const golv = (cy = 78) => `<ellipse cx="50" cy="${cy}" rx="42" ry="14" fill="${STEN}" opacity="0.25"/>`;
// En låga, med mitten i (x, y) och höjden h.
const laga = (x: number, y: number, h: number) =>
  `<path d="M${x} ${y - h}q${h * 0.45} ${h * 0.5} ${h * 0.3} ${h * 0.8}q-${h * 0.3} ${h * 0.35} -${h * 0.6} 0q-${h * 0.15} -${h * 0.4} ${h * 0.3} -${h * 0.8}z" fill="#e8a83a"/>` +
  `<path d="M${x} ${y - h * 0.55}q${h * 0.2} ${h * 0.3} ${h * 0.12} ${h * 0.45}q-${h * 0.12} ${h * 0.15} -${h * 0.24} 0q-${h * 0.06} -${h * 0.2} ${h * 0.12} -${h * 0.45}z" fill="#fff0b0"/>`;
// Föremålen ligger på en fläck ljus, som på ett bord.
const ljus = `<circle cx="50" cy="52" r="38" fill="#fff6dc" opacity="0.35"/>`;
// Krysset över en varelse som har fallit.
const KRYSS = `<path d="M18 18L82 82M82 18L18 82" stroke="${ROD}" stroke-width="5" stroke-linecap="round" opacity="0.75"/>`;

const B: Record<string, () => string> = {};

B.fackla = () => `${vagg()}
<path d="M44 40h12l-3 8h-6z" fill="${JARN}"/>
<rect x="47" y="46" width="6" height="40" rx="2" fill="${BRUN}"/>
<path d="M40 52h20" stroke="${JARN}" stroke-width="3" stroke-linecap="round"/>
<circle cx="50" cy="30" r="20" fill="#e8a83a" opacity="0.15"/>
${laga(50, 41, 26)}`;

// Ett galler av spetsiga järnstänger som rasar ner i en dörröppning.
B.fallgaller = () => `${vagg()}
<path d="M24 92V40a26 26 0 0 1 52 0v52z" fill="#1e1610"/>
${[30, 38, 46, 54, 62, 70].map((x: number) => `<path d="M${x - 1.6} 14h3.2V74h1.6l-3.2 9 -3.2 -9h1.6z" fill="#9a958c" stroke="${BLAECK}" stroke-width="0.7"/>`).join("")}
<rect x="24" y="22" width="52" height="4" fill="#8a857c" stroke="${BLAECK}" stroke-width="0.6"/><rect x="24" y="50" width="52" height="3" fill="#8a857c" stroke="${BLAECK}" stroke-width="0.6"/>
<path d="M20 10l6 4M80 10l-6 4M50 4v6" stroke="${BRUN}" stroke-width="1.6" stroke-linecap="round"/>`;

// Ett golv som ger efter: plattor som spricker och faller ner i mörker.
B.rasande_golv = () => `${vagg(6, 40)}
<path d="M6 46h88v48H6z" fill="${STEN}" opacity="0.35"/>
<path d="M22 56l14 -6 24 2 16 10 -6 18 -22 8 -20 -6 -10 -14z" fill="#140e09"/>
<path d="M30 74l6 -4 4 6zM58 60l7 2 -3 6zM44 84l6 -3 2 5z" fill="${MORK_STEN}"/>
<path d="M6 50l16 6M76 62l18 -6M60 52l10 -6M36 50l-8 -4M76 62l6 16" stroke="${BLAECK}" stroke-width="1.2" fill="none"/>`;

// Pilar ur små hål i väggen.
B.pilar = () => `${vagg()}
${[24, 46, 68].map((y: number) => `<circle cx="12" cy="${y}" r="3" fill="#140e09"/>`).join("")}
${[[24, 62], [46, 82], [68, 50]].map(([y, x]: number[]) => `<path d="M${x - 34} ${y}H${x}" stroke="${BRUN}" stroke-width="1.8"/><path d="M${x} ${y}l-6 -3v6z" fill="${JARN}"/><path d="M${x - 34} ${y}l-4 -3M${x - 34} ${y}l-4 3M${x - 30} ${y}l-4 -3M${x - 30} ${y}l-4 3" stroke="${ROD}" stroke-width="1"/><path d="M${x - 40} ${y - 4}h-8M${x - 42} ${y + 4}h-6" stroke="${STEN}" stroke-width="1" opacity="0.6"/>`).join("")}`;

// En söt, gulgrön dimma som väller fram.
B.dimma = () => `${vagg()}
${[[30, 70, 18], [56, 64, 22], [76, 74, 14], [44, 50, 14], [64, 46, 12], [20, 54, 10]].map(([x, y, r]: number[]) => `<circle cx="${x}" cy="${y}" r="${r}" fill="#b8c24a" opacity="0.45"/>`).join("")}
<path d="M14 82q12 -8 24 0t24 0t24 0" fill="none" stroke="#8a9a32" stroke-width="2" opacity="0.7"/>
<path d="M20 40q8 -6 16 0M60 30q8 -6 16 0" fill="none" stroke="#8a9a32" stroke-width="1.4" opacity="0.6"/>`;

// En grop full av små ormar.
B.ormgrop = () => `${vagg(6, 40)}
<ellipse cx="50" cy="66" rx="40" ry="22" fill="${STEN}" opacity="0.3"/>
<ellipse cx="50" cy="66" rx="32" ry="16" fill="#140e09"/>
${[[30, 66], [44, 72], [56, 62], [66, 70], [40, 60], [58, 74]].map(([x, y]: number[], i: number) => `<path d="M${x} ${y}q3 -4 6 0t6 0t6 0" fill="none" stroke="${i % 2 ? "#7a8a3a" : GRON}" stroke-width="2.2" stroke-linecap="round"/><circle cx="${x + 18}" cy="${y}" r="1.6" fill="#e8c040"/>`).join("")}`;

// Ett väldigt, genomskinligt skinn som har fastnat runt en.
B.skinn = () => `${vagg()}
<path d="M14 30q20 -14 36 0t36 0v50q-18 12 -36 0t-36 0z" fill="#efe6d0" opacity="0.7" stroke="${STEN}" stroke-width="1.2"/>
${[0, 1, 2, 3].map((r: number) => [0, 1, 2, 3, 4].map((c: number) => `<path d="M${20 + c * 14 + (r % 2) * 7} ${38 + r * 11}q4 -5 8 0" fill="none" stroke="${STEN}" stroke-width="0.9" opacity="0.8"/>`).join("")).join("")}
<path d="M50 30v52" stroke="${STEN}" stroke-width="0.8" stroke-dasharray="2 3" opacity="0.6"/>`;

// En väldig klocka i taket som slår.
B.klocka = () => `<rect x="6" y="6" width="88" height="8" fill="${MORK_STEN}" opacity="0.5"/>
<path d="M50 14v8" stroke="${JARN}" stroke-width="3"/>
<path d="M34 64q0 -40 16 -42q16 2 16 42l6 6H28z" fill="#a8823a" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M40 60q0 -26 8 -32" fill="none" stroke="#e0c070" stroke-width="2" opacity="0.6"/>
<circle cx="50" cy="76" r="5" fill="${JARN}"/>
<path d="M16 46q-6 10 0 20M10 40q-9 16 0 32M84 46q6 10 0 20M90 40q9 16 0 32" fill="none" stroke="${BRUN}" stroke-width="1.6" stroke-linecap="round"/>`;

// En varm vindpust som släcker lågan.
B.morker = () => `<rect x="4" y="4" width="92" height="92" rx="6" fill="#1a130c" opacity="0.85"/>
<path d="M44 34h12M50 28v6" stroke="${JARN}" stroke-width="2"/>
<path d="M40 38h20l-2 34H42z" fill="#2a2018" stroke="${JARN}" stroke-width="1.6"/>
<path d="M40 72h20" stroke="${JARN}" stroke-width="3"/>
<path d="M50 62q-3 -6 2 -12q-1 6 3 8" fill="none" stroke="#8a7f6e" stroke-width="1.4" opacity="0.8"/>
<path d="M50 50q-6 -8 0 -14q4 -6 -2 -12" fill="none" stroke="#8a7f6e" stroke-width="1" opacity="0.5"/>
<path d="M8 50q14 -4 26 0M10 58q12 -3 22 0M12 42q10 -3 18 0" fill="none" stroke="#c89a5a" stroke-width="1.4" stroke-linecap="round" opacity="0.7"/>`;

// Något blekt och mångbent som kryper ur en springa.
B.krypare = () => {
  const led = [0, 1, 2, 3, 4, 5].map((i: number) => [26 + i * 10, 56 - Math.sin(i / 1.7) * 8]);
  return `${vagg()}
<path d="M8 22q24 8 24 34q0 20 -6 38" fill="none" stroke="#140e09" stroke-width="4"/>
${led.map(([x, y]: number[]) => `<path d="M${f(x)} ${f(y)}l-5 -14 -4 -5M${f(x)} ${f(y)}l-4 16 -5 5" fill="none" stroke="#8a8270" stroke-width="1.6" stroke-linecap="round"/>`).join("")}
${led.map(([x, y]: number[]) => `<ellipse cx="${f(x)}" cy="${f(y)}" rx="7.5" ry="6" fill="#e6dfcf" stroke="#8a8270" stroke-width="1"/>`).join("")}
<ellipse cx="88" cy="52" rx="7" ry="6" fill="#efe9dc" stroke="#8a8270" stroke-width="1"/>
<path d="M93 48l4 -4M93 55l4 3" stroke="#8a8270" stroke-width="1.2" stroke-linecap="round"/>`;
};

// Något långt och väsande, som reser sig med öppen käft.
B.yngel = () => `${golv(84)}
<path d="M14 86q20 -6 30 -2t24 -8q10 -10 0 -22t-6 -24" fill="none" stroke="#1d2410" stroke-width="9" stroke-linecap="round"/>
<path d="M14 86q20 -6 30 -2t24 -8q10 -10 0 -22t-6 -24" fill="none" stroke="${GRON}" stroke-width="7" stroke-linecap="round"/>
<path d="M62 30l14 -8 4 6 -6 4 6 4 -4 4 -14 -6z" fill="${GRON}" stroke="#1d2410" stroke-width="1"/>
<circle cx="68" cy="27" r="1.6" fill="#e8c040"/>
<path d="M80 30l8 -2M88 28l3 -3M88 28l3 2" stroke="${ROD}" stroke-width="1.1" stroke-linecap="round"/>
<path d="M84 14q4 -2 6 2M86 8q6 -2 8 4" fill="none" stroke="${BRUN}" stroke-width="1.2" stroke-linecap="round"/>`;

// En gestalt i fjällrustning, med spjut.
B.fjallvakt = () => `${vagg()}
<path d="M72 8V92" stroke="${BRUN}" stroke-width="2.4"/><path d="M72 4l-4 10h8z" fill="${JARN}"/>
<path d="M38 90l4 -30h16l4 30z" fill="#3c4a32"/>
<path d="M34 64q-2 -22 16 -26q18 4 16 26z" fill="#4f5e3c" stroke="${BLAECK}" stroke-width="1"/>
${[0, 1, 2, 3].map((r: number) => [0, 1, 2, 3].map((c: number) => `<path d="M${38 + c * 7 + (r % 2) * 3.5} ${46 + r * 5}q3.5 4 7 0" fill="none" stroke="#a8b47a" stroke-width="0.9"/>`).join("")).join("")}
<path d="M40 30q10 -16 20 0v6H40z" fill="#4f5e3c" stroke="${BLAECK}" stroke-width="1"/>
<rect x="43" y="31" width="14" height="3" fill="#140e09"/>
<path d="M64 50l8 -6" stroke="#4f5e3c" stroke-width="5" stroke-linecap="round"/>`;

// En grönaktig skepnad som svävar.
B.gallgast = () => `<rect x="4" y="4" width="92" height="92" rx="6" fill="#2a2a1c" opacity="0.25"/>
<path d="M30 86q-4 -40 6 -56q14 -20 28 0q10 16 6 56l-7 -6 -6 8 -6 -8 -7 8 -7 -8z" fill="#a8c890" opacity="0.7" stroke="#5a7a48" stroke-width="1.2"/>
<ellipse cx="44" cy="42" rx="4" ry="6" fill="#1e2a16"/><ellipse cx="58" cy="42" rx="4" ry="6" fill="#1e2a16"/>
<ellipse cx="51" cy="58" rx="3.5" ry="5" fill="#1e2a16"/>
<path d="M20 50q-6 6 0 12M82 46q6 6 0 12" fill="none" stroke="#7a9a64" stroke-width="1.4" opacity="0.7"/>`;

// Ett väsen av vita ben.
B.benvaktare = () => `${vagg()}
<circle cx="50" cy="24" r="12" fill="#f2ecdd" stroke="#8a8270" stroke-width="1"/>
<ellipse cx="45" cy="23" rx="3" ry="3.6" fill="${BLAECK}"/><ellipse cx="55" cy="23" rx="3" ry="3.6" fill="${BLAECK}"/>
<path d="M50 27l-2 4h4z" fill="${BLAECK}"/><path d="M44 33h12" stroke="${BLAECK}" stroke-width="1" stroke-dasharray="1.5 1"/>
<path d="M50 36v38" stroke="#f2ecdd" stroke-width="3"/>
${[42, 49, 56, 63].map((y: number, i: number) => `<path d="M50 ${y}q-${14 - i * 2} 2 -${14 - i * 2} 8M50 ${y}q${14 - i * 2} 2 ${14 - i * 2} 8" fill="none" stroke="#f2ecdd" stroke-width="2.2" stroke-linecap="round"/>`).join("")}
<path d="M50 74l-10 18M50 74l10 18M36 42l-14 18M64 42l14 18" stroke="#f2ecdd" stroke-width="3" stroke-linecap="round"/>
<path d="M22 60l-2 4M78 60l2 4" stroke="#8a8270" stroke-width="2"/>`;

// Den glömda packningen: en sliten läderväska som ligger öppen, med
// något som glimmar i, och damm från taket.
B.packning = () => `${golv(80)}
<path d="M24 78q-2 -22 6 -30h40q8 8 6 30z" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.4"/>
<path d="M30 48q20 -18 40 0" fill="none" stroke="${BLAECK}" stroke-width="2.4"/>
<path d="M28 50l-6 -10h56l-6 10z" fill="#8a6234" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M36 62h28M40 70h20" stroke="${BLAECK}" stroke-width="1" opacity="0.5"/>
<circle cx="50" cy="44" r="4" fill="${GULD}"/><path d="M50 34v4M43 37l3 3M57 37l-3 3" stroke="${GULD}" stroke-width="1.2" stroke-linecap="round"/>
${[[30, 14], [46, 20], [62, 12], [70, 24], [38, 26]].map(([x, y]: number[]) => `<circle cx="${x}" cy="${y}" r="1.4" fill="${STEN}"/>`).join("")}`;

// Kistan: en tung kista med två hänglås.
B.kista = () => `${golv(82)}
<path d="M20 50h60v30H20z" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M20 50q0 -18 30 -18t30 18z" fill="#8a6234" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M20 50h60M28 34v46M72 34v46" stroke="${JARN}" stroke-width="2.4"/>
${[38, 62].map((x: number) => `<path d="M${x - 4} 56q0 -6 4 -6t4 6" fill="none" stroke="${JARN}" stroke-width="1.8"/><rect x="${x - 5.5}" y="56" width="11" height="9" rx="1.6" fill="${JARN}" stroke="${BLAECK}" stroke-width="0.8"/><circle cx="${x}" cy="60" r="1.2" fill="${BLAECK}"/>`).join("")}
<path d="M44 44l4 -6M56 44l-4 -6" stroke="${GULD}" stroke-width="1.2" opacity="0.8"/>`;

// Några mynt.
B.guld = () => `${ljus}
${[[30, 72], [44, 76], [58, 74], [72, 72], [38, 66], [52, 68], [66, 66], [46, 60], [58, 60], [52, 54]].map(([x, y]: number[]) => `<ellipse cx="${x}" cy="${y}" rx="9" ry="4" fill="${GULD}" stroke="#7a5a1a" stroke-width="1"/>`).join("")}
<path d="M64 36l3 -6 3 6 -3 6z" fill="#fff0b0"/>`;

// Uppe: öppningen med ljuset utanför och någon som går ut.
B.ut = () => `${vagg()}
<path d="M24 94V44a26 26 0 0 1 52 0v50z" fill="#f0c070"/>
<circle cx="50" cy="66" r="14" fill="#f8e0a0"/>
<path d="M24 78h52v16H24z" fill="#a8823a" opacity="0.6"/>
<path d="M24 94V44a26 26 0 0 1 52 0v50" fill="none" stroke="${MORK_STEN}" stroke-width="3"/>
<circle cx="50" cy="62" r="4" fill="#2a2018"/><path d="M45 88l2 -20h6l2 20z" fill="#2a2018"/>`;

// Döden: en släckt fackla med rök, på mörk botten.
B.dod = () => `<rect x="4" y="4" width="92" height="92" rx="6" fill="#1a130c" opacity="0.85"/>
<path d="M44 40h12l-3 8h-6z" fill="${JARN}"/>
<rect x="47" y="46" width="6" height="40" rx="2" fill="#4a3420"/>
<path d="M44 40q6 -4 12 0" fill="none" stroke="#2a2018" stroke-width="2"/>
<path d="M50 36q-6 -8 0 -14t0 -14" fill="none" stroke="#8a7f6e" stroke-width="1.6" opacity="0.7"/>
<path d="M54 34q4 -6 0 -10" fill="none" stroke="#8a7f6e" stroke-width="1.2" opacity="0.5"/>`;

// Legoknekten: en järnhatt över en sköld och ett svärd.
B.legoknekt = () => `${ljus}
<path d="M28 82l44 -50" stroke="#b8b4ac" stroke-width="4" stroke-linecap="round"/>
<path d="M30 74l10 10" stroke="${BRUN}" stroke-width="4" stroke-linecap="round"/>
<path d="M50 40l22 7q0 26 -22 40q-22 -14 -22 -40z" fill="#8a7a5a" stroke="${BLAECK}" stroke-width="1.4"/>
<path d="M50 46v34M34 56h32" stroke="${BRUN}" stroke-width="2"/>
<path d="M28 30q22 -22 44 0z" fill="${JARN}" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M20 31h60" stroke="${JARN}" stroke-width="4" stroke-linecap="round"/>`;

// Tjuven: en hand som sträcker sig efter en pung.
B.tjuv = () => `${ljus}
<path d="M58 84q-12 0 -12 -14q0 -10 8 -14h12q8 4 8 14q0 14 -16 14z" fill="#7a5a34" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M54 56q6 -6 12 0" fill="none" stroke="${BRUN}" stroke-width="2.4"/>
<ellipse cx="60" cy="88" rx="5" ry="2" fill="${GULD}"/><ellipse cx="70" cy="86" rx="4" ry="1.8" fill="${GULD}"/>
<path d="M10 30q14 2 24 10l10 8q4 4 0 7q-4 2 -8 -2l-4 -3 6 8q2 5 -3 5l-8 -8q-12 -6 -17 -14z" fill="#4a3a2c" stroke="${BLAECK}" stroke-width="1"/>
<path d="M36 46l8 -2M38 50l7 0" stroke="${BLAECK}" stroke-width="1" opacity="0.6"/>`;

// ---- Ormdjupets egna ----

// Facklan slocknar: en fackla där lågan har blivit en glöd och rök.
B.slocknad = () => `<rect x="4" y="4" width="92" height="92" rx="6" fill="#1a130c" opacity="0.7"/>
<path d="M44 40h12l-3 8h-6z" fill="${JARN}"/>
<rect x="47" y="46" width="6" height="40" rx="2" fill="${BRUN}"/>
<circle cx="50" cy="38" r="4" fill="#c8501a" opacity="0.8"/><circle cx="50" cy="38" r="9" fill="#c8501a" opacity="0.15"/>
<path d="M50 34q-5 -8 0 -14t0 -14" fill="none" stroke="#8a7f6e" stroke-width="1.6" opacity="0.7"/>`;

// Magikern: en spetsig hatt och en stav med ett blått ljus.
B.magiker = () => `${ljus}
<path d="M66 88l10 -62" stroke="${BRUN}" stroke-width="3.6" stroke-linecap="round"/>
<circle cx="76" cy="22" r="6" fill="#9fd0ff"/><circle cx="76" cy="22" r="12" fill="#9fd0ff" opacity="0.25"/>
<path d="M22 70l20 -52 20 52z" fill="#3a3a6a" stroke="${BLAECK}" stroke-width="1.4"/>
<path d="M14 70q28 -8 56 0q-28 10 -56 0z" fill="#2e2e58" stroke="${BLAECK}" stroke-width="1.2"/>
${[[34, 48], [44, 36], [48, 58]].map(([x, y]: number[]) => `<path d="M${x} ${y - 3}l1 2 2 1 -2 1 -1 2 -1 -2 -2 -1 2 -1z" fill="${GULD}"/>`).join("")}`;

// Fotspår: avtryck i den andras färg som går över golvet och bleknar.
const fot = (x: number, y: number, v: number, o: number) =>
  `<ellipse cx="${x}" cy="${y}" rx="4" ry="7" fill="#3a5a8a" opacity="${o}" transform="rotate(${v} ${x} ${y})"/>`;
B.fotspar = () => `${golv(60)}
${[0, 1, 2, 3, 4, 5].map((i: number) => fot(18 + i * 13, 82 - i * 9 + (i % 2) * 6, 55, 0.25 + i * 0.13)).join("")}`;

// En fackla på muren, som någon har satt upp: lågan, och ljuset på golvet.
B.uppsatt = () => `${vagg(6, 70)}
<ellipse cx="50" cy="82" rx="40" ry="10" fill="#e8a83a" opacity="0.25"/>
<path d="M40 50h20" stroke="${JARN}" stroke-width="3" stroke-linecap="round"/>
<path d="M50 50l-6 -14" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
<circle cx="44" cy="26" r="16" fill="#e8a83a" opacity="0.18"/>
${laga(43, 36, 20)}`;

// Ett ristat tecken: en pil ristad i en sten.
B.tecken = () => `${vagg()}
<rect x="20" y="26" width="60" height="48" rx="4" fill="${STEN}" opacity="0.55" stroke="${MORK_STEN}" stroke-width="1.4"/>
<path d="M30 50h34M56 40l10 10 -10 10" fill="none" stroke="${BLAECK}" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"/>
<path d="M30 50h34M56 40l10 10 -10 10" fill="none" stroke="#e8dcc0" stroke-width="1" stroke-linecap="round" opacity="0.6"/>`;

// Ljud genom väggen: ringar som går genom stenen.
B.ljud = () => `${vagg()}
<path d="M44 6h12v88H44z" fill="${MORK_STEN}" opacity="0.6"/>
${[8, 16, 24, 32].map((r: number, i: number) => `<path d="M${30 - r * 0.2} ${50 - r}q${-r * 0.8} ${r} 0 ${r * 2}" fill="none" stroke="${BRUN}" stroke-width="${2.4 - i * 0.4}" opacity="${0.9 - i * 0.18}"/>`).join("")}
${[8, 16, 24].map((r: number, i: number) => `<path d="M${70 + r * 0.2} ${50 - r}q${r * 0.8} ${r} 0 ${r * 2}" fill="none" stroke="${BRUN}" stroke-width="${2 - i * 0.4}" opacity="${0.5 - i * 0.12}"/>`).join("")}`;

// Viskningen: en död vandrares packning, och ord som stiger som rök.
B.viskning = () => `${golv(82)}
<path d="M28 80q-2 -16 4 -22h36q6 6 4 22z" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M34 58q16 -12 32 0" fill="none" stroke="${BLAECK}" stroke-width="2"/>
<path d="M50 50q-8 -8 0 -16t0 -16M58 46q6 -6 0 -12" fill="none" stroke="#b8b0a0" stroke-width="1.6" stroke-linecap="round" opacity="0.8"/>
${[[38, 24], [64, 20], [46, 12]].map(([x, y]: number[]) => `<path d="M${x} ${y}h6" stroke="#b8b0a0" stroke-width="1.4" stroke-linecap="round" opacity="0.6"/>`).join("")}`;

// Mötet: två facklor som möts, och ljuset mellan dem.
B.motet = () => `${golv(84)}
<circle cx="50" cy="40" r="30" fill="#e8a83a" opacity="0.18"/>
${[[30, -1], [70, 1]].map(([x, s]: number[]) => `<path d="M${x} 90l${s * -2} -40" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>${laga(x - s * 2, 50, 20)}`).join("")}`;

// Att få en fackla: en hand som räcker fram en fackla.
B.fick_fackla = () => `${ljus}
<path d="M22 70l40 -30" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
${laga(64, 40, 18)}
<path d="M10 76q10 -4 18 -10l8 -2q4 0 4 4l-6 4 8 0q4 2 0 6l-14 4q-10 2 -18 0z" fill="#c8a07a" stroke="${BLAECK}" stroke-width="1"/>`;

// motiv är motiven som finns.
export const motiv = Object.keys(B);

export type Bildval = { svag?: boolean; fallen?: boolean };

// bild ger kortets bild som SVG-text, nedtonad eller överkorsad.
export function bild(namn: string, opt: Bildval = {}): string {
  let inner = (B[namn] ?? B.fackla)();
  if (opt.svag) inner = `<g opacity="0.45" style="filter: grayscale(1)">${inner}</g>`;
  if (opt.fallen) inner = `<g opacity="0.6">${inner}</g>${KRYSS}`;
  return svg(inner);
}
