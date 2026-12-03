// Det vandraren har lagt ut (bruket.go, docs/punkterna.md, T10), som små
// tecken på minikartan, pergamentet och den platta kartan: kritans pil åt
// sitt håll, en triangel för en fälla man själv har lagt, ett streck salt,
// en prick för betet och en ljus prick för elden. Det som har brunnit ut
// eller är förbrukat skickar spelet inte, så det försvinner.
import type { Brukvy } from "./platt";

const HALL: Record<string, [number, number]> = {
  n: [0, -1], s: [0, 1], o: [1, 0], v: [-1, 0],
  no: [0.7, -0.7], nv: [-0.7, -0.7], so: [0.7, 0.7], sv: [-0.7, 0.7],
};

// ritaUtlagda ritar det utlagda. mitt ger mitten av en ruta på skärmen,
// storlek hur stort ett tecken är, och farg bläcket.
export function ritaUtlagda(
  c: CanvasRenderingContext2D,
  bruk: Brukvy[] | undefined,
  mitt: (x: number, y: number) => [number, number],
  storlek: number,
  farg: string,
) {
  if (!bruk?.length) return;
  c.save();
  c.strokeStyle = farg;
  c.fillStyle = farg;
  c.lineWidth = Math.max(1, storlek * 0.25);
  c.lineCap = "round";
  const b = storlek;
  for (const u of bruk) {
    const [sx, sy] = mitt(u.x, u.y);
    c.beginPath();
    switch (u.sort) {
      case "krita": {
        const [dx, dy] = HALL[u.hall ?? "n"] ?? [0, -1];
        const ex = sx + dx * b * 1.4, ey = sy + dy * b * 1.4;
        c.moveTo(sx - dx * b * 1.4, sy - dy * b * 1.4);
        c.lineTo(ex, ey);
        c.moveTo(ex - dx * b * 0.8 - dy * b * 0.6, ey - dy * b * 0.8 + dx * b * 0.6);
        c.lineTo(ex, ey);
        c.lineTo(ex - dx * b * 0.8 + dy * b * 0.6, ey - dy * b * 0.8 - dx * b * 0.6);
        c.stroke();
        break;
      }
      case "snubbla":
      case "sax":
      case "bjallra":
        c.moveTo(sx, sy - b);
        c.lineTo(sx + b, sy + b * 0.8);
        c.lineTo(sx - b, sy + b * 0.8);
        c.closePath();
        c.stroke();
        break;
      case "salt":
        c.moveTo(sx - b, sy);
        c.lineTo(sx + b, sy);
        c.stroke();
        break;
      case "eld":
        c.globalAlpha = 0.9;
        c.fillStyle = "#e8a83a";
        c.arc(sx, sy, b * 0.7, 0, Math.PI * 2);
        c.fill();
        c.fillStyle = farg;
        c.globalAlpha = 1;
        break;
      default: // betet
        c.arc(sx, sy, b * 0.45, 0, Math.PI * 2);
        c.fill();
    }
  }
  c.restore();
}
