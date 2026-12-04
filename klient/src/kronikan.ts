// Krönikan (docs/slutet.md, docs/ensam.md): när vandringen är slut
// berättar den vägen. Överst en karta på pergament med det som är
// utforskat på nivån man var på sist, vägen och var man dog. Under den
// höjdpunkterna i tidsordning, med sina minikort, och sist hur det
// slutade. Kvällen bygger krönikan en gång (kronika.go) och skickar den
// med kartan en gång; sidan ritar den.
import kartan from "../../data/kartan.json";
import { platsfarg } from "./farger";
import { t } from "./grund/texter";
import { el } from "./grund/vy";
import { bild } from "./kortbilder";
import { Minne } from "./minne";
import { ritaBlack, ritaPapper } from "./pergamentet";
import type { Chunkvy } from "./platt";
import type { Kortvy } from "./spelkort";

const F = kartan.kartan.pergamentet.farger;

type KronVandrare = {
  nr: number;
  namn: string;
  klass: string;
  ingang: [number, number];
  vag: [number, number][] | null;
  hojd: { takt: number; kort: Kortvy }[] | null;
  uppe?: boolean;
  uppVid?: string; // var hen gick upp (uppgangar.go)
  kvar?: boolean; // blev kvar i djupet när det grydde (natten.go)
  lamnade?: boolean; // lämnade vandringen i pausmenyn (docs/ljudet.md)
  uppX?: number;
  uppY?: number;
  dod?: boolean;
  orsak?: string;
  guld: number;
  djupast?: number; // den djupaste nivån, 1 överst (nivaer.go)
  sedd?: number; // hur många procent av den djupaste nivån hen såg (docs/storleken.md)
  borjan?: number; // nivån vandringen började på med -niva (docs/djupet-och-tyngden.md)
  gavs?: boolean; // föremål från början med -ge (docs/punkterna.md)
  hjarta?: boolean; // bar upp hjärtstenen från botten (docs/botten.md)
  vackte?: boolean; // djupet vaknade under vandringen (docs/hjartstenen.md)
  botten?: boolean; // stod på den nedersta nivån
  tal?: number; // vandringens tal, för den som kom upp (docs/botten.md, steg 6)
  langstBort: number;
  takter: number;
  foremal?: { namn: string; bild: string; kort: string; rader?: { text: string; ton?: string }[] }[]; // det hen bar upp
};

// Kronika är krönikan från kvällen (kronika i kronika.go).
export type Kronika = { takter: number; fro?: number; vandrare: KronVandrare[] };

export class Kronikan {
  private visad: Kronika | null = null;

  constructor(
    private rot: HTMLElement,
    private visaKort: (k: Kortvy) => void, // ett minikort som trycks upp
  ) {}

  glom() {
    this.visad = null;
    this.rot.replaceChildren();
  }

  // visa ritar krönikan, en gång för varje krönika.
  visa(k: Kronika, chunkar: Chunkvy[], n: number, taktMs: number) {
    if (this.visad === k) return;
    this.visad = k;
    const tid = (takter: number) => {
      const s = Math.round((takter * taktMs) / 1000);
      return s < 60 ? t("kronika_sek", { n: s }) : t("kronika_min", { n: Math.floor(s / 60) });
    };
    const karta = el("canvas", "kronika-karta");
    const rader = el("div", "kronika-rader");
    this.rot.replaceChildren(el("h2", "", t("kronika_rubrik")), karta, rader);

    // Namnet överst, i en spalt: spelet är för en (docs/ensam.md).
    const [a] = k.vandrare;
    const huvud = (v?: KronVandrare) => {
      const d = el("div", "kronika-namn");
      if (!v) return d;
      d.style.color = platsfarg(v.nr);
      d.append(el("strong", "", v.namn));
      return d;
    };
    rader.classList.add("ensam");
    rader.append(huvud(a));

    // Höjdpunkterna i tidsordning.
    type Rad = { takt: number; cell: HTMLElement };
    const alla: Rad[] = [];
    for (const v of k.vandrare) {
      for (const h of v.hojd ?? []) {
        const cell = el("div", "kronika-hand");
        const m = el("button", "minikort");
        m.innerHTML = bild(h.kort.bild, h.kort);
        m.title = h.kort.rubrik;
        m.onclick = () => this.visaKort(h.kort);
        const text = el("div");
        text.append(el("span", "svag", tid(h.takt) + " "), h.kort.rubrik);
        for (const r of h.kort.rader ?? []) text.append(el("div", "svag", r.text));
        cell.append(m, text);
        alla.push({ takt: h.takt, cell });
      }
    }
    alla.sort((x, y) => x.takt - y.takt);
    for (const r of alla) rader.append(r.cell);

    // Hur det slutade.
    const slut = (v?: KronVandrare) => {
      const d = el("div", "kronika-slut");
      if (!v) return d;
      d.style.borderColor = platsfarg(v.nr);
      const hur = v.uppe ? t("kronika_uppe", { guld: v.guld }) : v.dod ? (v.orsak ? t("kronika_dog", { orsak: v.orsak }) : t("kronika_dog_tyst")) : v.lamnade ? t("kronika_lamnade") : v.kvar ? t("kronika_kvar_djupet") : t("kronika_kvar");
      d.append(el("div", "", hur));
      if (v.uppVid) d.append(el("div", "svag", v.uppVid));
      if (v.djupast && v.djupast > 1) d.append(el("div", "", t("kronika_djupast", { niva: v.djupast })));
      if (v.sedd) d.append(el("div", "svag", t("kronika_sedd", { niva: v.djupast ?? 1, n: v.sedd })));
      if (v.hjarta) d.append(el("div", "", t("kronika_hjarta")));
      // Valet vid kistan i hjärtat (docs/hjartstenen.md, steg 3).
      if (v.vackte && !v.hjarta) d.append(el("div", "", t(v.uppe ? "kronika_vackte_undan" : "kronika_vackte")));
      else if (v.botten && !v.vackte && v.uppe) d.append(el("div", "", t("kronika_lat_bli")));
      if (v.tal) d.append(el("div", "", t("kronika_tal", { tal: v.tal })));
      if (v.borjan) d.append(el("div", "svag", t("kronika_borjan", { niva: v.borjan })));
      d.append(el("div", "svag", t("kronika_langst", { n: v.langstBort, tid: tid(v.takter) })));
      // Det hen bar upp, som små motiv som visar kortet.
      if (v.foremal?.length) {
        const rad = el("div", "kronika-foremal");
        rad.append(el("span", "svag", t("kronika_bar_upp")));
        for (const f of v.foremal) {
          const m = el("button", "minikort");
          m.innerHTML = bild(f.bild);
          m.title = f.namn;
          m.onclick = () => this.visaKort({ nr: -1, slag: "foremal", bild: f.bild, rubrik: f.namn, text: f.kort, rader: f.rader });
          rad.append(m);
        }
        d.append(rad);
      }
      return d;
    };
    rader.append(slut(a));

    requestAnimationFrame(() => this.ritaKartan(karta, k, chunkar, n));
  }

  // ritaKartan ritar det båda har utforskat, vägarna och märkena, så att
  // allt får plats i kartan.
  private ritaKartan(canvas: HTMLCanvasElement, k: Kronika, chunkar: Chunkvy[], n: number) {
    const minne = new Minne();
    for (const c of chunkar) minne.chunk(c, n);
    const punkter: [number, number][] = [];
    for (const v of k.vandrare) punkter.push(v.ingang, ...(v.vag ?? []));
    if (!punkter.length) return;
    // Ligger vägarna långt isär pressas det tomma mellan dem ihop till en
    // smal remsa, så att båda syns stort.
    const lador = k.vandrare.map((v) => {
      const xs = [v.ingang[0], ...(v.vag ?? []).map((p) => p[0])];
      return [Math.min(...xs), Math.max(...xs)];
    }).sort((a, b) => a[0] - b[0]);
    let c0 = Infinity, c1 = Infinity;
    if (lador.length === 2 && lador[1][0] - lador[0][1] > 40) [c0, c1] = [lador[0][1] + 10, lador[1][0] - 10];
    const remsa = 8;
    const fx = (x: number) => (x <= c0 ? x : x >= c1 ? x - (c1 - c0) + remsa : c0 + ((x - c0) / (c1 - c0)) * remsa);
    const xs = punkter.map((p) => fx(p[0]));
    const x0 = Math.min(...xs) - 6, x1 = Math.max(...xs) + 6;
    const y0 = Math.min(...punkter.map((p) => p[1])) - 6, y1 = Math.max(...punkter.map((p) => p[1])) + 6;
    const dpr = window.devicePixelRatio || 1;
    const w = canvas.clientWidth || 600;
    const h = Math.max(200, Math.min(420, (w * (y1 - y0)) / (x1 - x0)));
    canvas.style.height = h + "px";
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
    const g = canvas.getContext("2d")!;
    g.drawImage(ritaPapper(canvas.width, canvas.height), 0, 0);
    g.setTransform(dpr, 0, 0, dpr, 0, 0);
    const r = Math.min(w / (x1 - x0), h / (y1 - y0)); // en rutas sida
    const ox = (w - (x1 - x0) * r) / 2, oy = (h - (y1 - y0) * r) / 2;
    const skarm = (x: number, y: number): [number, number] => [ox + (fx(x) - x0) * r, oy + (y - y0) * r];

    // Det som är utforskat, i bläck.
    const tmp = document.createElement("canvas");
    for (const c of chunkar) {
      if (fx((c.cx + 1) * n) < x0 || fx(c.cx * n) > x1 || (c.cy + 1) * n < y0 || c.cy * n > y1) continue;
      ritaBlack(tmp, c, n, minne);
      const [sx, sy] = skarm(c.cx * n, c.cy * n);
      const [ex] = skarm((c.cx + 1) * n, c.cy * n);
      g.globalAlpha = 0.85;
      g.drawImage(tmp, sx, sy, ex - sx, n * r);
    }
    g.globalAlpha = 1;
    // Remsan där kartan är ihoppressad: två vågiga streck.
    if (c0 < Infinity) {
      const [mx] = skarm(c0 + (c1 - c0) / 2, 0);
      g.strokeStyle = F.kant;
      g.lineWidth = 1.5;
      for (const d of [-4, 4]) {
        g.beginPath();
        for (let y = 0; y <= h; y += 8) {
          const x = mx + d + Math.sin(y / 9) * 3;
          if (y === 0) g.moveTo(x, y);
          else g.lineTo(x, y);
        }
        g.stroke();
      }
    }

    // Vägarna, var sin i sin färg.
    for (const v of k.vandrare) {
      const vag = [v.ingang, ...(v.vag ?? [])];
      for (const [bredd, farg] of [[4, "rgba(42, 30, 18, .55)"], [2, platsfarg(v.nr)]] as const) {
        g.strokeStyle = farg;
        g.lineWidth = bredd;
        g.lineJoin = "round";
        g.beginPath();
        vag.forEach(([x, y], i) => {
          const [sx, sy] = skarm(x + 0.5, y + 0.5);
          if (i === 0 || hopp(vag[i - 1], [x, y])) g.moveTo(sx, sy);
          else g.lineTo(sx, sy);
        });
        g.stroke();
      }
      // Där vägen hoppade, nedför en trappa, i en klyfta eller med vagnen,
      // börjar den om med en liten ring i stället för att gå genom berget
      // (docs/punkterna.md, T4).
      g.strokeStyle = platsfarg(v.nr);
      g.lineWidth = 1.5;
      vag.forEach((p, i) => {
        if (i === 0 || !hopp(vag[i - 1], p)) return;
        const [sx, sy] = skarm(p[0] + 0.5, p[1] + 0.5);
        g.beginPath();
        g.arc(sx, sy, 4, 0, Math.PI * 2);
        g.stroke();
      });
      // Ingången, och där vägen slutade: ett kors för den som dog.
      const [ix, iy] = skarm(v.ingang[0] + 0.5, v.ingang[1] + 0.5);
      g.strokeStyle = platsfarg(v.nr);
      g.lineWidth = 2;
      g.beginPath();
      g.arc(ix, iy, 7, 0, Math.PI * 2);
      g.stroke();
      // Där hen gick upp, om det inte var vid ingången: tre trappsteg.
      if (v.uppVid && (v.uppX !== v.ingang[0] || v.uppY !== v.ingang[1])) {
        const [ux, uy] = skarm((v.uppX ?? 0) + 0.5, (v.uppY ?? 0) + 0.5);
        g.strokeStyle = platsfarg(v.nr);
        g.lineWidth = 2;
        g.beginPath();
        for (let i = 0; i < 3; i++) {
          g.moveTo(ux - 7 + i * 2, uy + 5 - i * 5);
          g.lineTo(ux + 7 - i * 2, uy + 5 - i * 5);
        }
        g.stroke();
      }
      const sista = v.vag?.[v.vag.length - 1];
      if (v.dod && sista) {
        const [dx, dy] = skarm(sista[0] + 0.5, sista[1] + 0.5);
        g.strokeStyle = F.black;
        g.lineWidth = 2.5;
        g.beginPath();
        g.moveTo(dx, dy - 8);
        g.lineTo(dx, dy + 8);
        g.moveTo(dx - 5, dy - 3);
        g.lineTo(dx + 5, dy - 3);
        g.stroke();
      }
    }
  }
}

// hopp är sant när vägen gick från a till b utan att gå steg för steg, som
// nedför en trappa eller med vagnen.
export function hopp(a: [number, number], b: [number, number]): boolean {
  return Math.max(Math.abs(a[0] - b[0]), Math.abs(a[1] - b[1])) > 1;
}
