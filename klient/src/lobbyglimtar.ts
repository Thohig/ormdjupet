// Glimtarna i trappans topp (docs/introscenen.md): det som händer en kort
// stund i mörkret nere i trappan, en åt gången. En varelse kryper förbi,
// står orörlig, glider förbi i sitt eget sken eller drar sig undan; två
// ögon glimmar; en fälla slår till; damm sipprar från taket eller djupet
// dånar. Allt byggs av varelserna och fällorna i modeller.ts. Vad som kan
// hända, var och hur ofta står i data/lobbyn.json (glimtar).
import * as THREE from "three";
import { sken } from "./grund/stil";
import * as M from "./modeller";

// Glimttyp är en glimt i data/lobbyn.json.
export type Glimttyp = {
  id: string;
  varelse?: string;
  falla?: string;
  gor: string;
  lager: number[];
  vikt: number;
  ljud: string;
  sken?: string;
  farg?: string;
};

// Glimt är en glimt som pågår: gruppen i scenen, hur länge den varar (ms),
// när ljudet kommer (0–1) och uppdatera, som får hur långt den har kommit
// (0–1) och tiden. skak är hur mycket kameran skakar just nu.
export type Glimt = {
  grupp: THREE.Group;
  langd: number;
  ljudVid: number;
  skak: number;
  uppdatera(p: number, t: number): void;
};

// Var glimten händer: lagrets avsats, mitt i trappan (x = 0), med golvet
// på y och avsatsen från z och bakåt (-z), bredd rutor bred.
// ljus är scenens ljus för glimtar, som glimten lånar: ett nytt ljus i
// scenen skulle bygga om alla shaders.
export type Glimtplats = { y: number; z: number; avsats: number; bredd: number; ljus: THREE.PointLight };

const mjuk = (x: number) => {
  const c = Math.min(1, Math.max(0, x));
  return c * c * (3 - 2 * c);
};
// in är 0 före a, 1 efter b, och mjukt däremellan.
const in_ = (p: number, a: number, b: number) => mjuk((p - a) / (b - a));

function skensprite(farg: string, storlek: number): THREE.Sprite {
  const s = new THREE.Sprite(new THREE.SpriteMaterial({ map: sken(), color: farg, transparent: true, depthWrite: false, blending: THREE.AdditiveBlending, fog: false }));
  s.scale.setScalar(storlek);
  return s;
}

// byggGlimt bygger glimten typ på platsen. r är slumpen ur fröet.
export function byggGlimt(typ: Glimttyp, pl: Glimtplats, r: () => number): Glimt | null {
  const g = new THREE.Group();
  g.position.set(0, pl.y, pl.z - pl.avsats * 0.4);
  const halv = pl.bredd / 2;
  const sida = r() < 0.5 ? -1 : 1;
  const glimt = (langd: number, ljudVid: number, uppdatera: (p: number, t: number) => void): Glimt => {
    const gl: Glimt = { grupp: g, langd, ljudVid, skak: 0, uppdatera: (p, t) => uppdatera.call(gl, p, t) };
    return gl;
  };
  const figur = typ.varelse ? M.varelse(typ.varelse, typ.farg) : null;
  if (typ.varelse && !figur) return null;

  switch (typ.gor) {
    case "kryper": {
      // Något kryper tvärs över avsatsen, från mur till mur.
      const f = figur!;
      f.grupp.rotation.y = (sida * Math.PI) / 2;
      g.add(f.grupp);
      return glimt(4200, 0.25, (p, t) => {
        f.grupp.position.x = sida * (-halv - 0.6 + (pl.bredd + 1.2) * in_(p, 0.05, 0.95));
        f.steg(t, true);
      });
    }
    case "star": {
      // Något står orörligt längst bak, och syns bara medan ett sken
      // fladdrar till.
      const f = figur!;
      f.grupp.position.set(sida * 0.4, 0, -pl.avsats * 0.15);
      g.add(f.grupp);
      const ljus = pl.ljus;
      ljus.color.set(0xffa64a);
      ljus.intensity = 0;
      ljus.position.set(-sida * 0.6, 1.2, -pl.avsats * 0.1);
      g.add(ljus);
      return glimt(5200, 0.35, (p, t) => {
        const upp = in_(p, 0.2, 0.4) * (1 - in_(p, 0.65, 0.9));
        ljus.intensity = upp * (1.8 + 0.6 * Math.sin(t / 70) + 0.3 * Math.sin(t / 23));
        f.grupp.visible = p < 0.92;
        f.steg(t, false);
      });
    }
    case "glider": {
      // En skepnad glider förbi i sitt eget sken.
      const f = figur!;
      f.grupp.rotation.y = (-sida * Math.PI) / 2;
      const ljus = pl.ljus;
      ljus.color.set(typ.sken ?? "#8fe0a8");
      ljus.position.set(0, 0.8, 0);
      const glod = skensprite(typ.sken ?? "#8fe0a8", 1.4);
      glod.position.y = 0.7;
      const hel = new THREE.Group();
      hel.add(f.grupp, ljus, glod);
      g.add(hel);
      return glimt(4800, 0.3, (p, t) => {
        hel.position.set(sida * (halv + 0.6 - (pl.bredd + 1.2) * in_(p, 0.05, 0.95)), 0.15 + Math.sin(t / 400) * 0.08, -0.6);
        const syns = in_(p, 0, 0.15) * (1 - in_(p, 0.85, 1));
        ljus.intensity = 2.2 * syns;
        (glod.material as THREE.SpriteMaterial).opacity = 0.5 * syns;
        f.steg(t, true);
      });
    }
    case "drar_sig_undan": {
      // Något långt och mörkt ligger i trappan och drar sig undan nedåt,
      // fort, innan man hinner se vad det är.
      const f = figur!;
      f.grupp.rotation.y = Math.PI;
      g.add(f.grupp);
      return glimt(3200, 0.15, (p, t) => {
        const bort = in_(p, 0.15, 0.8);
        f.grupp.position.set(sida * 0.3, -bort * 1.4, -0.4 - bort * 4.5);
        f.grupp.visible = p < 0.85;
        f.steg(t, true);
      });
    }
    case "ogon": {
      // Två ögon som glimmar i mörkret, blinkar och slocknar.
      const ogon = [-1, 1].map((s) => {
        const o = skensprite(typ.sken ?? "#e8d070", 0.16);
        o.position.set(sida * 0.5 + s * 0.11, 0.75, -pl.avsats * 0.4);
        g.add(o);
        return o;
      });
      return glimt(4000, 0, (p) => {
        const blink = (p > 0.38 && p < 0.42) || (p > 0.6 && p < 0.63) ? 0 : 1;
        const syns = in_(p, 0.1, 0.25) * (1 - in_(p, 0.75, 0.9)) * blink;
        for (const o of ogon) (o.material as THREE.SpriteMaterial).opacity = syns;
      });
    }
    case "pilar": {
      // Pilar skjuter ut ur muren, och sitter sedan i golvet.
      const efter = M.falla("pilar");
      if (!efter) return null;
      efter.visible = false;
      g.add(efter);
      const ben = new THREE.MeshLambertMaterial({ color: 0xe8e0cc });
      const pilar = [0, 1, 2].map((i) => {
        const pil = new THREE.Mesh(new THREE.CylinderGeometry(0.018, 0.018, 0.55, 5).rotateZ(Math.PI / 2), ben);
        pil.position.set(0, 0.6 + i * 0.18, -0.3 + i * 0.3);
        g.add(pil);
        return pil;
      });
      return glimt(4000, 0.2, (p) => {
        const flyg = in_(p, 0.2, 0.35);
        pilar.forEach((pil, i) => {
          pil.position.x = sida * (-halv + (pl.bredd + 0.2) * Math.min(1, flyg * (1 + i * 0.15)));
          pil.visible = p > 0.2 && flyg < 1;
        });
        efter.visible = flyg >= 1 && p < 0.95;
      });
    }
    case "faller": {
      // Ett galler rasar ner från taket, tvärs över trappan.
      const galler = M.falla("fallgaller");
      if (!galler) return null;
      galler.scale.set(pl.bredd / 1.3, 1.2, 1);
      g.add(galler);
      const gl = glimt(4200, 0.32, (p) => {
        const fall = in_(p, 0.15, 0.32);
        galler.position.y = (1 - fall * fall) * 3;
        galler.visible = p < 0.95;
        gl.skak = p > 0.32 && p < 0.4 ? 0.04 : 0;
      });
      return gl;
    }
    case "rasar": {
      // Golvet ger vika, och stenarna faller ner i mörkret.
      const hal = M.falla("rasande_golv");
      if (!hal) return null;
      hal.visible = false;
      hal.position.set(sida * 0.3, 0.01, 0);
      g.add(hal);
      const sten = new THREE.MeshLambertMaterial({ color: 0x6e665a });
      const stenar = [0, 1, 2, 3, 4].map((i) => {
        const st = new THREE.Mesh(new THREE.DodecahedronGeometry(0.08 + r() * 0.08, 0), sten);
        st.position.set(sida * 0.3 + (r() - 0.5) * 0.7, 0.05, (r() - 0.5) * 0.7);
        st.userData.fart = 0.8 + i * 0.15;
        g.add(st);
        return st;
      });
      const gl = glimt(4200, 0.3, (p) => {
        hal.visible = p > 0.3 && p < 0.95;
        for (const st of stenar) {
          const fall = Math.max(0, p - 0.3) * st.userData.fart;
          st.position.y = 0.05 - fall * fall * 30;
          st.visible = p < 0.95 && st.position.y > -3;
        }
        gl.skak = p > 0.28 && p < 0.36 ? 0.03 : 0;
      });
      return gl;
    }
    case "valler": {
      // Dimma väller upp ur golvet och sjunker undan.
      const dimma = M.falla("dimma");
      if (!dimma) return null;
      dimma.position.set(sida * 0.2, 0, -0.3);
      g.add(dimma);
      return glimt(5000, 0.2, (p) => {
        const upp = in_(p, 0.15, 0.45) * (1 - in_(p, 0.7, 0.98));
        dimma.scale.set(0.2 + upp * 0.9, 0.2 + upp * 1.1, 0.2 + upp * 0.9);
        dimma.visible = upp > 0.01;
      });
    }
    case "damm":
    case "dan": {
      // Damm sipprar ner från taket; när djupet dånar skakar det också.
      const antal = 80;
      const pos = new Float32Array(antal * 3);
      const fart: number[] = [];
      for (let i = 0; i < antal; i++) {
        pos.set([(r() - 0.5) * pl.bredd, 3, (r() - 0.5) * pl.avsats], i * 3);
        fart.push(0.6 + r() * 0.8);
      }
      const geo = new THREE.BufferGeometry();
      geo.setAttribute("position", new THREE.BufferAttribute(pos, 3));
      const damm = new THREE.Points(geo, new THREE.PointsMaterial({ color: 0xd8c8a8, size: 0.035, transparent: true, opacity: 0.7, depthWrite: false }));
      g.add(damm);
      const dan = typ.gor === "dan";
      const gl = glimt(dan ? 6000 : 4500, dan ? 0.05 : 0.15, (p) => {
        const a = geo.getAttribute("position") as THREE.BufferAttribute;
        for (let i = 0; i < antal; i++) {
          const fall = Math.max(0, p - 0.15 - (i % 10) * 0.03) * fart[i];
          a.setY(i, 3 - fall * fall * 8);
        }
        a.needsUpdate = true;
        (damm.material as THREE.PointsMaterial).opacity = 0.7 * (1 - in_(p, 0.75, 1));
        gl.skak = dan ? 0.05 * in_(p, 0.05, 0.25) * (1 - in_(p, 0.5, 0.9)) : 0;
      });
      return gl;
    }
  }
  return null;
}
