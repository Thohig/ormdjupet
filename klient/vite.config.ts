// Bygger klienten (docs/grunden.md). Inget byggt checkas in.
//
//   vite build              till dist/, för den lokala servern (Go läser
//                           dist/ från disk)
//   vite build --mode sida  till sida/, för Pages, där kvällen körs i
//                           skalet; verktyg/bygg-sida.sh lägger spelet i
//                           WebAssembly bredvid
//
// Sidorna är vanliga HTML-filer i klient/, var och en med sina moduler i
// src/. Vite ger de byggda filerna hashade namn, så att en ny version slår
// igenom direkt även när webbläsaren har sparat den gamla.
import { readFileSync } from "node:fs";
import { defineConfig } from "vite";

// Licenserna för det som byggs in ska följa med i skripten. Minifieringen
// tar bort licenskommentarerna, så de läggs först i varje skript som
// innehåller paketet. Licenstexterna står också i LICENSES/.
type Paket = { namn: string; url: string; licens: string; moduler: string };

const paket: Paket[] = [
  { namn: "Trystero", url: "https://github.com/dmotz/trystero", licens: "../LICENSES/trystero.txt", moduler: "/node_modules/@trystero-p2p/" },
  { namn: "noble-secp256k1", url: "https://github.com/paulmillr/noble-secp256k1", licens: "../LICENSES/noble-secp256k1.txt", moduler: "/node_modules/@noble/secp256k1/" },
  { namn: "three.js", url: "https://threejs.org", licens: "../LICENSES/three.js.txt", moduler: "/node_modules/three/" },
];

function banner(p: Paket): string {
  return "/*! Innehåller " + p.namn + " (" + p.url + ").\n\n" + readFileSync(p.licens, "utf8").trim() + "\n*/";
}

// sidor är HTML-sidorna som byggs. Nya sidor läggs till här.
const sidor = {
  spelarsidan: "index.html",
  skal: "skal.html",
  kortbilder: "kortbilder.html",
  dekorbilder: "dekorbilder.html",
  ljudbilder: "ljudbilder.html",
};

// version är byggets versionsnummer: början av commiten på GitHub, annars
// tiden. Filerna Vite inte ger hashade namn, wasm_exec.js och spelet i
// WebAssembly, laddas med det (grund/arbetare.ts), eftersom Pages låter
// webbläsaren spara filerna en stund.
declare const process: { env: Record<string, string | undefined> };
const version = (process.env.GITHUB_SHA || "").slice(0, 8) || Date.now().toString(36);

export default defineConfig(({ mode }) => ({
  base: "./",
  define: { __VERSION__: JSON.stringify(version) },
  worker: { format: "es" },
  plugins: [
    {
      name: "licenser",
      generateBundle(_, bundle) {
        for (const chunk of Object.values(bundle)) {
          if (chunk.type !== "chunk") continue;
          const med = paket.filter((p) => chunk.moduleIds.some((id) => id.includes(p.moduler)));
          if (med.length) chunk.code = med.map(banner).join("\n") + "\n" + chunk.code;
        }
      },
    },
  ],
  build: {
    outDir: mode === "sida" ? "../sida" : "dist",
    emptyOutDir: true,
    target: "es2022",
    // three.js är ensam runt 700 kB; spelarsidan laddar den ändå direkt.
    chunkSizeWarningLimit: 1500,
    rollupOptions: { input: sidor },
  },
}));
