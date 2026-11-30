// Stilen för en karta snett ovanifrån: texturer
// ritade på canvas (sten, murverk, trä och sken), den målade ytan där
// kanterna mörknar och ovansidorna ljusnar, en tunn mörk kontur kring
// figurer och saker, och texturer som läggs efter läget i världen så att
// stenarna är lika stora överallt. Inget här vet något om spelet.
import * as THREE from "three";

// --- Texturerna -------------------------------------------------------

// Ett eget frö, så att texturerna ser likadana ut varje gång.
let seed = 7;
export function slump(): number {
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
}

// sattFro ställer fröet, så att en textur kan ritas likadant igen.
export function sattFro(s: number): void {
  seed = s;
}

export function hamtaFro(): number {
  return seed;
}

export function duk(w: number, h: number): [HTMLCanvasElement, CanvasRenderingContext2D] {
  const c = document.createElement("canvas");
  c.width = w;
  c.height = h;
  return [c, c.getContext("2d")!];
}

// textur gör en canvas till en textur som upprepas.
export function textur(c: HTMLCanvasElement, upprepa = true): THREE.CanvasTexture {
  const t = new THREE.CanvasTexture(c);
  t.colorSpace = THREE.SRGBColorSpace;
  t.anisotropy = 4;
  if (upprepa) t.wrapS = t.wrapT = THREE.RepeatWrapping;
  t.userData.delad = true;
  return t;
}

const sparade = new Map<string, THREE.Texture>();

// spara ritar en textur första gången den behövs och sparar den.
export function spara(nyckel: string, gor: () => THREE.Texture): THREE.Texture {
  let t = sparade.get(nyckel);
  if (!t) {
    t = gor();
    sparade.set(nyckel, t);
  }
  return t;
}

// varie ger en färg nära bas, där varje kanal kan gå upp eller ner med spann.
export function varie(bas: number[], spann: number): string {
  const d = (slump() - 0.5) * spann;
  return `rgb(${bas.map((v) => Math.max(0, Math.min(255, Math.round(v + d + (slump() - 0.5) * spann * 0.3)))).join(",")})`;
}

// sten fyller rutan (rx, ry, w, h) med en huggen sten: grundfärg, fläckar,
// en ljusare övre kant och en mörkare undre, som om ljuset kom snett uppifrån.
export function sten(x: CanvasRenderingContext2D, rx: number, ry: number, w: number, h: number, bas: number[], fog: number, sprickor = 0.3): void {
  const r = Math.min(w, h) * 0.12;
  x.save();
  x.beginPath();
  x.roundRect(rx + fog, ry + fog, w - fog * 2, h - fog * 2, r);
  x.clip();
  x.fillStyle = varie(bas, 34);
  x.fillRect(rx, ry, w, h);
  for (let i = 0; i < (w * h) / 18; i++) {
    const v = slump() < 0.5 ? 0 : 255;
    x.fillStyle = `rgba(${v},${v},${v},${slump() * 0.07})`;
    const s = 1 + slump() * 3;
    x.fillRect(rx + slump() * w, ry + slump() * h, s, s);
  }
  const g = x.createLinearGradient(rx, ry, rx + w * 0.3, ry + h);
  g.addColorStop(0, "rgba(255,240,215,0.16)");
  g.addColorStop(0.5, "rgba(0,0,0,0)");
  g.addColorStop(1, "rgba(0,0,0,0.28)");
  x.fillStyle = g;
  x.fillRect(rx, ry, w, h);
  if (slump() < sprickor) {
    x.strokeStyle = "rgba(20,16,12,0.55)";
    x.lineWidth = 1.2;
    x.beginPath();
    let px = rx + slump() * w, py = ry + slump() * h * 0.3;
    x.moveTo(px, py);
    for (let i = 0; i < 4; i++) {
      px += (slump() - 0.5) * w * 0.3;
      py += h * 0.2;
      x.lineTo(px, py);
    }
    x.stroke();
  }
  x.restore();
}

// stengolv är oregelbundna stenplattor i rader, med fogar och lite mossa i
// fogarna. bas är stenens färg.
export function stengolv(namn = "stengolv", bas = [112, 102, 88]): THREE.Texture {
  return spara(namn, () => {
    const N = 512;
    const [c, x] = duk(N, N);
    x.fillStyle = "#2b2520";
    x.fillRect(0, 0, N, N);
    let y = 0;
    while (y < N - 4) {
      const h = Math.min(N - y, 70 + slump() * 50);
      let xx = -slump() * 60;
      while (xx < N) {
        const w = 80 + slump() * 90;
        sten(x, xx, y, w, h, bas, 3);
        xx += w;
      }
      y += h;
    }
    for (let i = 0; i < 900; i++) {
      x.fillStyle = `rgba(${70 + slump() * 30},${90 + slump() * 40},${40 + slump() * 20},${slump() * 0.3})`;
      x.fillRect(slump() * N, slump() * N, 2, 2);
    }
    return textur(c);
  });
}

// murverk är stenblock i förband, som går ihop när mönstret upprepas.
export function murverk(namn = "murverk", bas = [176, 166, 150]): THREE.Texture {
  return spara(namn, () => {
    const N = 256;
    const [c, x] = duk(N, N);
    x.fillStyle = "#3a332c";
    x.fillRect(0, 0, N, N);
    const rad = N / 4;
    const block = (bx: number, by: number, w: number) => {
      const s0 = hamtaFro();
      sten(x, bx, by, w, rad, bas, 2.5);
      if (bx + w > N) {
        sattFro(s0);
        sten(x, bx - N, by, w, rad, bas, 2.5);
      }
    };
    for (let r = 0; r < 4; r++) {
      let bx = r % 2 ? N / 4 : 0;
      const slut = bx + N;
      for (let i = 0; i < 4; i++) {
        const w = i === 3 ? slut - bx : (N / 4) * (0.75 + slump() * 0.5);
        block(bx, r * rad, w);
        bx += w;
      }
    }
    return textur(c);
  });
}

// kullersten är små rundade stenar tätt intill varandra. bas är stenens
// färg.
export function kullersten(namn = "kullersten", bas = [104, 104, 100]): THREE.Texture {
  return spara(namn, () => {
    const N = 256;
    const [c, x] = duk(N, N);
    x.fillStyle = "#221f1c";
    x.fillRect(0, 0, N, N);
    const steg = 32;
    for (let ry = 0; ry < N / steg; ry++) {
      for (let rx = 0; rx < N / steg; rx++) {
        const w = steg * (0.8 + slump() * 0.3), h = steg * (0.75 + slump() * 0.3);
        const px = rx * steg + (ry % 2) * (steg / 2) + (slump() - 0.5) * 4;
        const py = ry * steg + (slump() - 0.5) * 4;
        // Stenen ritas en gång till på andra sidan, så att mönstret går ihop.
        const s0 = hamtaFro();
        sten(x, px, py, w, h, bas, 2.5, 0.1);
        if (px + w > N) {
          sattFro(s0);
          sten(x, px - N, py, w, h, bas, 2.5, 0.1);
        }
      }
    }
    return textur(c);
  });
}

// jord är packad jord med grus och småsten. bas är jordens färg.
export function jord(namn = "jord", bas = [110, 92, 72]): THREE.Texture {
  return spara(namn, () => {
    const N = 256;
    const [c, x] = duk(N, N);
    x.fillStyle = varie(bas, 10);
    x.fillRect(0, 0, N, N);
    for (let i = 0; i < 220; i++) {
      const r = 6 + slump() * 22;
      const g = x.createRadialGradient(0, 0, 0, 0, 0, r);
      const v = slump() < 0.5 ? "0,0,0" : "255,235,210";
      g.addColorStop(0, `rgba(${v},${0.05 + slump() * 0.06})`);
      g.addColorStop(1, `rgba(${v},0)`);
      const px = slump() * N, py = slump() * N;
      for (const [dx, dy] of [[0, 0], [N, 0], [-N, 0], [0, N], [0, -N]]) {
        x.save();
        x.translate(px + dx, py + dy);
        x.fillStyle = g;
        x.fillRect(-r, -r, r * 2, r * 2);
        x.restore();
      }
    }
    for (let i = 0; i < 1400; i++) {
      x.fillStyle = varie([bas[0] - 30, bas[1] - 30, bas[2] - 30], 40);
      const s = 1 + slump() * 2.5;
      x.fillRect(slump() * N, slump() * N, s, s);
    }
    return textur(c);
  });
}

// tra är plankor med ådring. bas är träets färg.
export function tra(namn = "tra", bas = [120, 78, 44]): THREE.Texture {
  return spara(namn, () => {
    const N = 128;
    const [c, x] = duk(N, N);
    const plank = N / 4;
    for (let i = 0; i < 4; i++) {
      x.fillStyle = varie(bas, 26);
      x.fillRect(i * plank, 0, plank, N);
      for (let j = 0; j < 14; j++) {
        x.strokeStyle = `rgba(40,22,10,${0.15 + slump() * 0.25})`;
        x.lineWidth = 0.6 + slump();
        x.beginPath();
        const px = i * plank + slump() * plank;
        x.moveTo(px, 0);
        x.bezierCurveTo(px + (slump() - 0.5) * 8, N * 0.3, px + (slump() - 0.5) * 8, N * 0.7, px + (slump() - 0.5) * 6, N);
        x.stroke();
      }
      x.fillStyle = "rgba(20,10,4,0.7)";
      x.fillRect(i * plank, 0, 1.5, N);
    }
    return textur(c);
  });
}

// sken är ett mjukt sken: vitt i mitten och genomskinligt utåt, färgat av
// materialet.
export function sken(): THREE.Texture {
  return spara("sken", () => {
    const [c, x] = duk(128, 128);
    const g = x.createRadialGradient(64, 64, 0, 64, 64, 62);
    g.addColorStop(0, "rgba(255,255,255,0.9)");
    g.addColorStop(0.35, "rgba(255,255,255,0.4)");
    g.addColorStop(1, "rgba(255,255,255,0)");
    x.fillStyle = g;
    x.fillRect(0, 0, 128, 128);
    return textur(c, false);
  });
}

// --- Shaderna ---------------------------------------------------------

// Skuggning är det en shader kan lägga till i ett Lambert-material:
// varld ger vVarld (läget i världen) och vNormV (normalen i världen),
// varldsUv lägger materialets bild efter läget i världen, skala rutor per
// bild, och malad ger den målade ytan. egen är kod som läggs till sist,
// för spelet.
export type Skuggning = {
  varldsUv?: number;
  malad?: boolean;
  uniforms?: Record<string, THREE.IUniform>;
  fragmentHuvud?: string; // deklarationer överst i fragmentshadern
  efterFarg?: string; // efter <color_fragment>, där diffuseColor kan ändras
  efterEmissive?: string; // efter <emissivemap_fragment>, där totalEmissiveRadiance kan ändras
  sist?: string; // före <opaque_fragment>, efter den målade ytan, där outgoingLight kan ändras
  nyckel?: string; // skiljer egna shaders åt i three.js
};

// skugga lägger skuggningen på materialet.
export function skugga(m: THREE.Material, s: Skuggning): void {
  m.onBeforeCompile = (sh) => {
    if (s.uniforms) Object.assign(sh.uniforms, s.uniforms);
    sh.vertexShader = sh.vertexShader
      .replace("#include <common>", "#include <common>\nvarying vec3 vVarld;\nvarying vec3 vNormV;")
      .replace("#include <project_vertex>", `#include <project_vertex>
        vec4 grundV = vec4(transformed, 1.0);
        vec3 grundN = normal; // objectNormal finns inte i alla material
        #ifdef USE_INSTANCING
          grundV = instanceMatrix * grundV;
          grundN = mat3(instanceMatrix) * grundN;
        #endif
        vVarld = (modelMatrix * grundV).xyz;
        vNormV = normalize(mat3(modelMatrix) * grundN);`);
    let f = sh.fragmentShader.replace("#include <common>", "#include <common>\nvarying vec3 vVarld;\nvarying vec3 vNormV;\n" + (s.fragmentHuvud ?? ""));
    if (s.varldsUv) {
      f = f.replace("#include <map_fragment>", `vec2 wuv = abs(vNormV.y) > 0.5 ? vVarld.xz : vec2(abs(vNormV.x) > 0.5 ? vVarld.z : vVarld.x, vVarld.y);
        diffuseColor *= texture2D(map, wuv / ${s.varldsUv.toFixed(2)});`);
    }
    if (s.efterFarg) f = f.replace("#include <color_fragment>", "#include <color_fragment>\n" + s.efterFarg);
    if (s.efterEmissive) f = f.replace("#include <emissivemap_fragment>", "#include <emissivemap_fragment>\n" + s.efterEmissive);
    if (s.malad) {
      f = f.replace("#include <opaque_fragment>", `{
        vec3 mV = isOrthographic ? vec3(0.0, 0.0, 1.0) : normalize(vViewPosition);
        float mKant = clamp(dot(normal, mV), 0.0, 1.0);
        float mUpp = dot(normal, normalize((viewMatrix * vec4(0.0, 1.0, 0.0, 0.0)).xyz));
        outgoingLight *= mix(0.3, 1.0, smoothstep(0.12, 0.6, mKant));
        outgoingLight *= 1.0 - 0.4 * clamp(-mUpp, 0.0, 1.0);
        outgoingLight += diffuseColor.rgb * 0.28 * smoothstep(0.45, 0.9, mUpp);
      }
      #include <opaque_fragment>`);
    }
    if (s.sist) f = f.replace("#include <opaque_fragment>", s.sist + "\n#include <opaque_fragment>");
    sh.fragmentShader = f;
  };
  m.customProgramCacheKey = () => ["skugga", s.varldsUv ?? 0, s.malad ? 1 : 0, s.nyckel ?? ""].join("/");
}

// --- Konturerna -------------------------------------------------------

// Konturen: varje målad del får ett mörkt skal som bara syns bakifrån och
// sticker ut en aning, så att det blir en tunn mörk linje kring figuren.
// Alla skal delar ett material, så att kartan kan slå av dem på en gång
// när den behöver gå lättare.
const KONTUR = new THREE.MeshBasicMaterial({ color: 0x16110c, side: THREE.BackSide });
KONTUR.onBeforeCompile = (s) => {
  s.vertexShader = s.vertexShader.replace("#include <begin_vertex>", "#include <begin_vertex>\n\ttransformed += normalize(normal) * 0.016;");
};

// konturer slår på eller av konturen kring allt.
export function konturer(pa: boolean): void {
  KONTUR.visible = pa;
}

// konturera ger varje ogenomskinlig Lambert-del i o en kontur.
export function konturera(o: THREE.Object3D): void {
  const delar: THREE.Mesh[] = [];
  o.traverse((m) => {
    if (m instanceof THREE.Mesh && !m.userData.kontur && m.material instanceof THREE.MeshLambertMaterial && !m.material.transparent) delar.push(m);
  });
  for (const m of delar) {
    const k = new THREE.Mesh(m.geometry, KONTUR);
    k.userData.kontur = true;
    k.castShadow = false;
    m.add(k);
  }
}

// --- Material ---------------------------------------------------------

const maladeMaterial = new Map<string, THREE.MeshLambertMaterial>();

// malat ger ett delat Lambert-material med den målade ytan, i färgen.
export function malat(farg: THREE.ColorRepresentation, extra: { emissive?: number; emissiveIntensity?: number } = {}): THREE.MeshLambertMaterial {
  const c = new THREE.Color(farg);
  const k = c.getHexString() + JSON.stringify(extra);
  let m = maladeMaterial.get(k);
  if (!m) {
    m = new THREE.MeshLambertMaterial({ color: c, emissive: extra.emissive ?? 0, emissiveIntensity: extra.emissiveIntensity ?? 1 });
    skugga(m, { malad: true });
    maladeMaterial.set(k, m);
  }
  return m;
}
