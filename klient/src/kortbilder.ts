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

// Dånet (docs/natten.md): en mur som spricker, damm och sten som faller,
// och mörker nedanför. Inget visar vad som dånar.
B.danet = () => `<rect x="4" y="60" width="92" height="36" rx="4" fill="#140e09" opacity="0.8"/>
${vagg(6, 60)}
<path d="M50 6l-6 14 8 8 -10 12 6 10 -4 10" fill="none" stroke="${BLAECK}" stroke-width="2.4" stroke-linejoin="round"/>
<path d="M44 20l-14 4M52 28l16 -2M42 40l-16 8M48 50l14 6" fill="none" stroke="${BLAECK}" stroke-width="1.4"/>
${[[30, 66, 4], [58, 72, 3], [70, 64, 5], [40, 80, 3], [64, 86, 2.5]].map(([x, y, r]: number[]) => `<rect x="${x - r}" y="${y - r}" width="${r * 2}" height="${r * 1.6}" rx="1" fill="${MORK_STEN}" transform="rotate(${x % 40} ${x} ${y})"/>`).join("")}
${[[36, 58], [52, 62], [60, 56], [46, 70]].map(([x, y]: number[]) => `<circle cx="${x}" cy="${y}" r="1.2" fill="${STEN}" opacity="0.8"/>`).join("")}`;

// Ljusschaktet: dagsljus som faller ner, och två facklor i det.
B.schaktet = () => `<rect x="4" y="4" width="92" height="92" rx="6" fill="#1a130c" opacity="0.6"/>
<path d="M38 4h24l14 84H24z" fill="#fff6d8" opacity="0.55"/>
<path d="M44 4h12l6 84H38z" fill="#fffbe8" opacity="0.6"/>
${golv(86)}
${[[40, -1], [60, 1]].map(([x, s]: number[]) => `<path d="M${x} 92l${s * -2} -30" stroke="${BRUN}" stroke-width="4" stroke-linecap="round"/>${laga(x - s * 2, 62, 14)}`).join("")}`;

// Gryningen: en trappa upp mot ett ljust hål långt ovanför, utom räckhåll.
B.gryningen = () => `<rect x="4" y="4" width="92" height="92" rx="6" fill="#120d09" opacity="0.85"/>
<circle cx="50" cy="16" r="10" fill="#f2c4a0" opacity="0.8"/>
<circle cx="50" cy="16" r="20" fill="#f2c4a0" opacity="0.18"/>
${[0, 1, 2, 3, 4].map((i: number) => `<rect x="${30 + i * 4}" y="${84 - i * 10}" width="${40 - i * 8}" height="6" fill="${MORK_STEN}" opacity="${0.9 - i * 0.15}"/>`).join("")}
<path d="M47 94v-8h6v8" fill="#2a2018"/>`;

// Att få en fackla: en hand som räcker fram en fackla.
B.fick_fackla = () => `${ljus}
<path d="M22 70l40 -30" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
${laga(64, 40, 18)}
<path d="M10 76q10 -4 18 -10l8 -2q4 0 4 4l-6 4 8 0q4 2 0 6l-14 4q-10 2 -18 0z" fill="#c8a07a" stroke="${BLAECK}" stroke-width="1"/>`;

// Föremålen (docs/foremalen.md): var och ett på en fläck ljus, som på ett
// bord, så att de syns också i ryggsäcken.
const L = "#8a6234"; // ljust läder
const SILVER = "#b8b4aa";

B.laderhuva = () => `${ljus}
<path d="M26 66q-2 -34 24 -38t24 38q-6 6 -10 4l-2 -18q-12 -8 -24 0l-2 18q-4 2 -10 -4z" fill="${L}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M36 44q14 -8 28 0M50 28v14" stroke="${BLAECK}" stroke-width="1" opacity="0.5" fill="none"/>`;

B.jarnhjalm = () => `${ljus}
<path d="M24 64q0 -36 26 -36t26 36z" fill="#7a7670" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M24 64h52v6H24z" fill="#5a5650" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M47 50h6v26h-6z" fill="#5a5650" stroke="${BLAECK}" stroke-width="1"/>
<path d="M30 44q20 -14 40 0" stroke="${SILVER}" stroke-width="1.4" fill="none" opacity="0.7"/>`;

B.benamulett = () => `${ljus}
<path d="M30 22q20 30 40 0" stroke="${BRUN}" stroke-width="1.6" fill="none"/>
<path d="M44 46q6 -6 12 0l-2 18q4 4 0 8h-8q-4 -4 0 -8z" fill="#efe6cc" stroke="${BLAECK}" stroke-width="1.4"/>
<circle cx="50" cy="56" r="2.4" fill="${BRUN}"/>`;

B.laderjacka = () => `${ljus}
<path d="M36 26l-16 10 4 22 8 -2v28h36V56l8 2 4 -22 -16 -10q-6 8 -14 8t-14 -8z" fill="${L}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M50 34v50" stroke="${BLAECK}" stroke-width="1.2"/>
${[44, 54, 64, 74].map((y: number) => `<circle cx="53" cy="${y}" r="1.4" fill="${GULD}"/>`).join("")}`;

B.ringbrynja = () => `${ljus}
<path d="M34 24l-14 10 4 22 8 -2v30h36V54l8 2 4 -22 -14 -10q-8 6 -16 6t-16 -6z" fill="#8a8680" stroke="${BLAECK}" stroke-width="1.6"/>
${Array.from({ length: 24 }, (_, i) => `<circle cx="${36 + (i % 6) * 6 + (Math.floor(i / 6) % 2) * 3}" cy="${42 + Math.floor(i / 6) * 9}" r="2.6" fill="none" stroke="${SILVER}" stroke-width="0.9"/>`).join("")}`;

B.mork_mantel = () => `${ljus}
<path d="M40 20h20l18 66q-28 8 -56 0z" fill="#2a2434" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M40 20q10 10 20 0" fill="none" stroke="#4a4258" stroke-width="2"/>
<circle cx="50" cy="26" r="3" fill="${GULD}"/>
<path d="M44 40l-6 40M56 40l6 40" stroke="#4a4258" stroke-width="1" opacity="0.7"/>`;

B.kortsvard = () => `${ljus}
<path d="M48 14h4l2 50h-8z" fill="${SILVER}" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M36 64h28v5H36z" fill="${JARN}" stroke="${BLAECK}" stroke-width="1"/>
<path d="M47 69h6v14h-6z" fill="${BRUN}"/><circle cx="50" cy="86" r="4" fill="${GULD}" stroke="${BLAECK}" stroke-width="0.8"/>`;

B.stridsyxa = () => `${ljus}
<path d="M30 84L66 22" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
<path d="M58 22q-14 -2 -18 12l20 10q12 -10 4 -22zM66 24q12 2 12 16l-14 -2z" fill="${SILVER}" stroke="${BLAECK}" stroke-width="1.4"/>`;

B.rund_skold = () => `${ljus}
<circle cx="50" cy="52" r="30" fill="#8a6234" stroke="${JARN}" stroke-width="4"/>
<path d="M50 22v60M20 52h60" stroke="#6b4a24" stroke-width="1.4" opacity="0.7"/>
<circle cx="50" cy="52" r="8" fill="${JARN}" stroke="${BLAECK}" stroke-width="1"/>`;

B.oljelykta = () => `${ljus}
<path d="M42 22q8 -8 16 0" fill="none" stroke="${JARN}" stroke-width="2"/>
<path d="M38 28h24l-2 8H40z" fill="${JARN}"/>
<rect x="40" y="36" width="20" height="34" rx="3" fill="#f0d080" opacity="0.6" stroke="${JARN}" stroke-width="2"/>
${laga(50, 64, 18)}
<path d="M36 70h28v8H36z" fill="${JARN}" stroke="${BLAECK}" stroke-width="1"/>`;

B.trollstav = () => `${ljus}
<path d="M38 88q4 -30 10 -52q2 -8 -2 -14" stroke="${BRUN}" stroke-width="4" fill="none" stroke-linecap="round"/>
<circle cx="50" cy="20" r="7" fill="#5fb0a0" stroke="${BLAECK}" stroke-width="1.2"/>
<circle cx="50" cy="20" r="14" fill="#5fb0a0" opacity="0.2"/>`;

B.mjuka_stovlar = () => `${ljus}
${[34, 58].map((x: number) => `<path d="M${x} 30h12v34q8 2 10 10H${x}z" fill="#7a6a58" stroke="${BLAECK}" stroke-width="1.4"/><path d="M${x} 74h22" stroke="#b8a890" stroke-width="3"/>`).join("")}`;

B.jarnskodda_kangor = () => `${ljus}
${[30, 56].map((x: number) => `<path d="M${x} 34h14v30q10 2 12 12H${x}z" fill="${L}" stroke="${BLAECK}" stroke-width="1.4"/><path d="M${x - 1} 76h28v5H${x - 1}z" fill="${JARN}"/><path d="M${x} 50h14" stroke="${JARN}" stroke-width="3"/>`).join("")}`;

B.kopparring = () => `${ljus}
<ellipse cx="50" cy="56" rx="20" ry="14" fill="none" stroke="#b8703a" stroke-width="7"/>
<ellipse cx="50" cy="56" rx="20" ry="14" fill="none" stroke="#e0a070" stroke-width="2" opacity="0.7"/>
<path d="M64 38l3 -6 3 6 -3 6z" fill="#fff0b0"/>`;

B.guldpung = () => `${ljus}
<path d="M34 46q-10 30 16 34t16 -34z" fill="${L}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M36 46q14 -8 28 0" stroke="${BRUN}" stroke-width="3" fill="none"/>
<path d="M40 40l10 -12 10 12" fill="none" stroke="${BLAECK}" stroke-width="1.4"/>
<ellipse cx="62" cy="80" rx="7" ry="3" fill="${GULD}" stroke="#7a5a1a" stroke-width="0.8"/>`;

B.ljuskupa = () => `${ljus}
<path d="M30 30q-10 22 0 44l14 -10V40z" fill="${SILVER}" stroke="${BLAECK}" stroke-width="1.4"/>
${laga(60, 54, 20)}
<path d="M66 40l14 -8M70 52h14M66 64l14 8" stroke="#e8a83a" stroke-width="2" stroke-linecap="round" opacity="0.7"/>`;

// --- Fler föremål och drycker (docs/fler-foremal.md) ---

B.vadarstovlar = () => `${ljus}
${[32, 56].map((x: number) => `<path d="M${x} 20h14v46q8 2 10 10H${x}z" fill="#3e3428" stroke="${BLAECK}" stroke-width="1.4"/><path d="M${x} 28h14" stroke="#6a5a44" stroke-width="3"/>`).join("")}
<path d="M18 84q16 -6 32 0t32 0" stroke="#5a7a8a" stroke-width="3" fill="none" opacity="0.7"/>`;

B.dyrkar = () => `${ljus}
<rect x="30" y="58" width="40" height="18" rx="4" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.4"/>
${[38, 46, 54, 62].map((x: number, i: number) => `<path d="M${x} 58V${30 + i * 3}q0 -6 ${i % 2 ? 6 : -6} -8" stroke="${JARN}" stroke-width="2.4" fill="none" stroke-linecap="round"/>`).join("")}`;

B.fackelskold = () => `${ljus}
<circle cx="46" cy="58" r="22" fill="${BRUN}" stroke="${BLAECK}" stroke-width="2"/>
<circle cx="46" cy="58" r="6" fill="${JARN}"/>
<path d="M64 44l6 -4v-10" stroke="${JARN}" stroke-width="3" fill="none"/>
<rect x="67" y="24" width="5" height="14" rx="1" fill="${BRUN}"/>
${laga(69.5, 24, 14)}`;

B.ugglemask = () => `${ljus}
<path d="M24 36q26 -18 52 0q2 30 -26 44q-28 -14 -26 -44z" fill="#c9b48a" stroke="${BLAECK}" stroke-width="1.6"/>
<circle cx="39" cy="48" r="8" fill="${BLAECK}"/><circle cx="61" cy="48" r="8" fill="${BLAECK}"/>
<path d="M47 58l3 8 3 -8z" fill="${BRUN}"/>
<path d="M28 30l-4 -10 10 8M72 30l4 -10 -10 8" fill="#c9b48a" stroke="${BLAECK}" stroke-width="1.2"/>`;

B.klatterkrok = () => `${ljus}
<path d="M50 20v26" stroke="${JARN}" stroke-width="4"/>
<path d="M50 46q-16 0 -16 -14M50 46q16 0 16 -14M50 46v8" stroke="${JARN}" stroke-width="4" fill="none" stroke-linecap="round"/>
<path d="M50 54q-14 10 0 18t0 18" stroke="#a08a5a" stroke-width="3" fill="none"/>`;

B.kristallsplitter = () => `${ljus}
<path d="M50 22l12 26 -12 34 -12 -34z" fill="#8fd0ff" stroke="#4d5a6e" stroke-width="1.6"/>
<path d="M50 22l4 26 -4 34" stroke="#e8f6ff" stroke-width="1.4" fill="none"/>
<path d="M70 38q6 6 0 12M76 34q10 10 0 20" stroke="#8fd0ff" stroke-width="2" fill="none" opacity="0.8"/>`;

B.manstenen = () => `${ljus}
<ellipse cx="50" cy="62" rx="18" ry="12" fill="none" stroke="#9a958c" stroke-width="6"/>
<circle cx="50" cy="46" r="11" fill="#dfe6f0" stroke="#7a8494" stroke-width="2"/>
<path d="M46 42q6 -2 8 4" stroke="#ffffff" stroke-width="2" fill="none" opacity="0.8"/>`;

B.djupjarn = () => `${ljus}
<path d="M48 84V40l4 -20 4 20v44z" fill="${JARN}" stroke="${BLAECK}" stroke-width="1.4"/>
<path d="M40 70h24" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
<path d="M52 24v40" stroke="#9a958c" stroke-width="1.2" opacity="0.8"/>`;

B.sovande_ringen = () => `${ljus}
<ellipse cx="50" cy="56" rx="20" ry="14" fill="none" stroke="${MORK_STEN}" stroke-width="7"/>
<path d="M40 52q10 8 20 0" stroke="${BLAECK}" stroke-width="2" fill="none"/>
<path d="M42 54l-2 4M50 56v4M58 54l2 4" stroke="${BLAECK}" stroke-width="1.4"/>`;

B.viskande_kronan = () => `${ljus}
<path d="M26 70l4 -30 12 14 8 -22 8 22 12 -14 4 30z" fill="#a8822a" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M26 70h48v6H26z" fill="#7a5a1a"/>
<path d="M18 40q-6 6 0 12M82 40q6 6 0 12M12 36q-10 10 0 20M88 36q10 10 0 20" stroke="${GRON}" stroke-width="2" fill="none" opacity="0.8"/>`;

B.blyhandsken = () => `${ljus}
<path d="M34 80V46q0 -6 5 -6v-12q0 -4 4 -4t4 4v-4q0 -4 4 -4t4 4v4q0 -4 4 -4t4 4v28q4 -6 8 -2l-8 16v10z" fill="#6c7078" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M34 80h32" stroke="${BLAECK}" stroke-width="3"/>`;

B.halva_medaljongen = () => `${ljus}
<path d="M50 30a20 20 0 0 0 0 40l4 -8 -6 -6 6 -6 -6 -6 6 -6z" fill="#c8ccd4" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M50 30q-6 -10 0 -12" stroke="#9a958c" stroke-width="2" fill="none"/>
<path d="M42 44q-4 6 0 12" stroke="#ffffff" stroke-width="2" fill="none" opacity="0.7"/>`;

B.tvillinglyktan = () => `${ljus}
<path d="M42 22q8 -8 16 0" fill="none" stroke="${JARN}" stroke-width="2"/>
<rect x="36" y="30" width="28" height="40" rx="3" fill="#f0d080" opacity="0.5" stroke="${JARN}" stroke-width="2"/>
${laga(44, 62, 16)}${laga(56, 62, 16)}
<path d="M34 70h32v8H34z" fill="${JARN}" stroke="${BLAECK}" stroke-width="1"/>`;

// En flaska med en färg, för dryckerna.
const flaska = (farg: string, extra = "") => `${ljus}
<path d="M44 22h12v14q14 8 14 26q0 20 -20 20t-20 -20q0 -18 14 -26z" fill="${farg}" opacity="0.85" stroke="${BLAECK}" stroke-width="1.6"/>
<rect x="43" y="16" width="14" height="7" rx="2" fill="${BRUN}"/>
<path d="M38 56q4 -10 10 -12" stroke="#ffffff" stroke-width="2.4" fill="none" opacity="0.5"/>${extra}`;

B.lakedryck = () => flaska("#9a2a1e");
B.ugglebrygd = () => flaska("#5a6a4a", `<path d="M54 30l10 -14 -2 12z" fill="#c9b48a" stroke="${BLAECK}" stroke-width="1"/>`);
B.tystnaden = () => flaska("#cfe0ea");
B.svampbrygd = () => flaska("#3a8a78", `<circle cx="50" cy="64" r="4" fill="#5ac4aa"/><circle cx="58" cy="58" r="2.5" fill="#5ac4aa"/>`);
B.fackelolja = () => `${ljus}
<path d="M34 40q0 -10 16 -10t16 10v30q0 12 -16 12t-16 -12z" fill="#8a5a38" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M40 30v-6h20v6" fill="none" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M60 52q14 2 16 14" stroke="#2a2018" stroke-width="4" fill="none" stroke-linecap="round"/>
${laga(50, 22, 10)}`;
B.bitter_rot = () => `${ljus}
<path d="M50 22q-8 20 0 34t-6 30M50 40q12 6 18 20M50 50q-14 4 -20 16" stroke="#6a4a2a" stroke-width="5" fill="none" stroke-linecap="round"/>
<path d="M46 22q4 -8 10 -4" stroke="${GRON}" stroke-width="4" fill="none"/>`;
B.skalen = () => `${ljus}
<path d="M46 18h8v12q10 6 10 20v30H36V50q0 -14 10 -20z" fill="#4a1a2a" stroke="${BLAECK}" stroke-width="1.6"/>
${[22, 70].map((x: number) => `<path d="M${x} 58h12l-2 12h-8z" fill="#b8a890" stroke="${BLAECK}" stroke-width="1.2"/><path d="M${x + 6} 70v8M${x + 2} 80h8" stroke="#b8a890" stroke-width="2"/>`).join("")}`;

// --- Delade händelser (docs/delade.md) och väckelsen (docs/vackelsen.md) ---

B.spak = () => `${vagg()}${golv()}
<rect x="34" y="66" width="32" height="12" rx="2" fill="${JARN}" stroke="${BLAECK}" stroke-width="1.4"/>
<path d="M50 70L66 30" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
<circle cx="67" cy="28" r="5" fill="${JARN}"/>
<path d="M20 40h8M20 48h8M20 56h8" stroke="${JARN}" stroke-width="2" opacity="0.6"/>`;

B.sluss = () => `${vagg(6, 50)}
<path d="M6 58h88v36H6z" fill="#3a5a6a" opacity="0.7"/>
<rect x="38" y="20" width="24" height="44" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M50 20V8M42 8h16" stroke="${JARN}" stroke-width="3"/>
<path d="M16 72q10 -6 20 0t20 0t20 0" stroke="#8fc0d0" stroke-width="2" fill="none"/>`;

B.eldskal = () => `${vagg()}${golv()}
<path d="M30 58h40l-6 14H36z" fill="${JARN}" stroke="${BLAECK}" stroke-width="1.4"/>
<path d="M44 72l-4 12M56 72l4 12" stroke="${JARN}" stroke-width="3"/>
<circle cx="50" cy="40" r="22" fill="#e8a83a" opacity="0.18"/>
${laga(42, 58, 22)}${laga(56, 58, 26)}`;

B.brunn = () => `${golv(70)}
<ellipse cx="50" cy="44" rx="28" ry="10" fill="#140e09" stroke="${STEN}" stroke-width="5"/>
<path d="M22 44v26q28 14 56 0V44" fill="${MORK_STEN}" opacity="0.8"/>
<path d="M28 44V14h44v30" stroke="${BRUN}" stroke-width="4" fill="none"/>
<path d="M50 14v22" stroke="#a08a5a" stroke-width="1.6"/>`;

B.spegel = () => `${vagg()}
<ellipse cx="50" cy="48" rx="20" ry="28" fill="#c8d8e0" stroke="#7a5a2a" stroke-width="5"/>
<path d="M40 34q6 -6 14 -4" stroke="#ffffff" stroke-width="2.4" fill="none" opacity="0.8"/>
<circle cx="54" cy="52" r="6" fill="${BLAECK}" opacity="0.35"/>
<path d="M44 86l6 -10 6 10" fill="${BRUN}"/>`;

B.laga = () => `<rect x="0" y="0" width="100" height="100" fill="#1a120c" opacity="0.15"/>
<circle cx="50" cy="52" r="30" fill="#8fd0ff" opacity="0.15"/>
${laga(50, 70, 40)}
<path d="M50 30q-6 10 0 16" stroke="#8fd0ff" stroke-width="2" fill="none" opacity="0.8"/>`;

B.lagbararen = () => `${golv()}
<path d="M30 80q-4 -30 20 -46q24 16 20 46z" fill="#2a2420" stroke="${BLAECK}" stroke-width="1.6"/>
<circle cx="44" cy="46" r="3" fill="#e8a83a"/><circle cx="56" cy="46" r="3" fill="#e8a83a"/>
<path d="M68 56l10 -10" stroke="${BLAECK}" stroke-width="3"/>
${laga(80, 46, 16)}`;

B.irrbloss = () => `<circle cx="50" cy="50" r="34" fill="#8fd0ff" opacity="0.12"/>
<circle cx="50" cy="50" r="18" fill="#bfe6ff" opacity="0.35"/>
<circle cx="50" cy="50" r="8" fill="#ffffff" opacity="0.9"/>
<path d="M50 58q-10 14 -4 26M50 58q8 12 14 20" stroke="#bfe6ff" stroke-width="2" fill="none" opacity="0.6"/>`;

B.vackt = () => `${golv()}
<path d="M34 80l8 -34h16l8 34" fill="${BRUN}" opacity="0.5"/>
<circle cx="50" cy="38" r="9" fill="${BRUN}" opacity="0.6"/>
<circle cx="50" cy="44" r="30" fill="#e8a83a" opacity="0.15"/>
${laga(64, 58, 20)}`;

// --- Det som kräver två (tva.go, docs/motet.md) ---

// Ett tungt galler i ett valv, lyft, och en platta i golvet framför.
B.tunga_gallret = () => `${vagg()}
<path d="M26 84V36a24 24 0 0 1 48 0v48z" fill="#1e1610"/>
${[33, 43, 53, 63].map((x: number) => `<rect x="${x}" y="10" width="5" height="40" fill="${JARN}" stroke="${BLAECK}" stroke-width="0.8"/>`).join("")}
<rect x="28" y="22" width="44" height="5" fill="${JARN}" stroke="${BLAECK}" stroke-width="0.8"/><rect x="28" y="42" width="44" height="5" fill="${JARN}" stroke="${BLAECK}" stroke-width="0.8"/>
<path d="M30 92l8 -8h24l8 8z" fill="${MORK_STEN}" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M76 30q8 20 -6 60" stroke="${BLAECK}" stroke-width="1.6" stroke-dasharray="3 2" fill="none"/>`;

// Två spakar på var sin sida av en vägg, med kedjor in i den.
B.dubbla_spakar = () => `${golv()}
<rect x="44" y="10" width="12" height="78" fill="${STEN}" stroke="${BLAECK}" stroke-width="1.2"/>
${[18, 66].map((x: number) => `<rect x="${x}" y="68" width="16" height="10" rx="2" fill="${JARN}" stroke="${BLAECK}" stroke-width="1.2"/>`).join("")}
<path d="M26 70L18 40M74 70L82 40" stroke="${BRUN}" stroke-width="4" stroke-linecap="round"/>
<circle cx="18" cy="38" r="4" fill="${ROD}"/><circle cx="82" cy="38" r="4" fill="${ROD}"/>
<path d="M34 72h10M56 72h10" stroke="${JARN}" stroke-width="2" stroke-dasharray="3 2"/>`;

// En kammare med två kistor och guld.
B.skattkammare = () => `${vagg()}${golv(80)}
${[22, 56].map((x: number) => `<rect x="${x}" y="52" width="24" height="18" rx="2" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.4"/><path d="M${x} 52q12 -12 24 0" fill="#7a5a2a" stroke="${BLAECK}" stroke-width="1.4"/><rect x="${x + 10}" y="56" width="4" height="6" fill="${GULD}"/>`).join("")}
${[30, 44, 50, 62, 70].map((x: number, i: number) => `<circle cx="${x}" cy="${80 + (i % 2) * 4}" r="3.5" fill="${GULD}" stroke="${BLAECK}" stroke-width="0.6"/>`).join("")}`;

// En lång kista med ett lås i var ände, och två händer.
B.tvillingkista = () => `${golv()}
<rect x="16" y="46" width="68" height="28" rx="3" fill="${BRUN}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M16 46q34 -18 68 0" fill="#7a5a2a" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M36 40v34M64 40v34" stroke="${JARN}" stroke-width="3"/>
<rect x="18" y="54" width="7" height="10" fill="${GULD}" stroke="${BLAECK}" stroke-width="0.8"/><rect x="75" y="54" width="7" height="10" fill="${GULD}" stroke="${BLAECK}" stroke-width="0.8"/>
<path d="M10 64q4 -6 10 -4M90 64q-4 -6 -10 -4" stroke="#c89a6a" stroke-width="5" stroke-linecap="round" fill="none"/>`;

// Ett galler med en regel som dras åt sidan.
B.regel = () => `${vagg()}
${[28, 40, 52, 64].map((x: number) => `<rect x="${x}" y="14" width="4" height="72" fill="${JARN}" stroke="${BLAECK}" stroke-width="0.6"/>`).join("")}
<rect x="20" y="46" width="56" height="8" rx="2" fill="#8a6a3a" stroke="${BLAECK}" stroke-width="1.2"/>
<rect x="76" y="42" width="10" height="16" rx="2" fill="${JARN}" stroke="${BLAECK}" stroke-width="1.2"/>
<path d="M14 50h-6l4 -4M8 50l4 4" stroke="${BLAECK}" stroke-width="1.6" fill="none"/>`;

// Läkningen (nara.go, docs/motet.md): två händer som möts, och ett hjärta
// som går från den ena till den andra i ett varmt sken.
B.lakning = () => `${golv(86)}
<circle cx="50" cy="44" r="26" fill="#e8a83a" opacity="0.2"/>
<path d="M8 82l18 -20q6 -6 14 -2l10 6" fill="none" stroke="${BRUN}" stroke-width="7" stroke-linecap="round" stroke-linejoin="round"/>
<path d="M92 82l-18 -20q-6 -6 -14 -2l-10 6" fill="none" stroke="${BRUN}" stroke-width="7" stroke-linecap="round" stroke-linejoin="round"/>
<path d="M50 56q-18 -12 -18 -24q0 -12 11 -12q7 0 7 8q0 -8 7 -8q11 0 11 12q0 12 -18 24z" fill="${ROD}" stroke="${BLAECK}" stroke-width="1.6"/>
<path d="M40 30q2 -4 6 -4" stroke="#f0c0b0" stroke-width="2" fill="none" stroke-linecap="round"/>`;

// Lägerelden: en ring av stenar, elden och två facklor lutade mot den.
B.lagerelden = () => `${golv(76)}
<circle cx="50" cy="48" r="34" fill="#e8a83a" opacity="0.16"/>
${[[22, 76], [32, 82], [46, 84], [60, 84], [72, 80], [80, 74], [26, 68], [76, 66]].map(([x, y]: number[]) => `<ellipse cx="${x}" cy="${y}" rx="6" ry="4" fill="${MORK_STEN}" stroke="${BLAECK}" stroke-width="1"/>`).join("")}
<path d="M30 74l40 -10M32 64l38 10" stroke="${BRUN}" stroke-width="5" stroke-linecap="round"/>
${laga(42, 66, 26)}${laga(56, 66, 34)}${laga(50, 70, 18)}
<path d="M14 84l14 -40M86 84l-14 -40" stroke="${BRUN}" stroke-width="4" stroke-linecap="round"/>
${laga(28, 46, 10)}${laga(72, 46, 10)}`;

// motiv är motiven som finns.
export const motiv = Object.keys(B);

// utanLjus tar bort ljusfläcken under ett föremål, för säcken, där det
// ligger direkt på lädret (docs/kolumnen.md).
export type Bildval = { svag?: boolean; fallen?: boolean; utanLjus?: boolean };

// bild ger kortets bild som SVG-text, nedtonad eller överkorsad.
export function bild(namn: string, opt: Bildval = {}): string {
  let inner = (B[namn] ?? B.fackla)();
  if (opt.utanLjus) inner = inner.split(ljus).join("");
  if (opt.svag) inner = `<g opacity="0.45" style="filter: grayscale(1)">${inner}</g>`;
  if (opt.fallen) inner = `<g opacity="0.6">${inner}</g>${KRYSS}`;
  return svg(inner);
}
