// Platsernas färger: pricken i lobbyn och på värdsidan har samma färg för
// samma plats. Åtta, en för varje plats, som går att skilja åt i mörker.
const farger = ["#e6b450", "#6fb3e0", "#e07a7a", "#8fc38a", "#c39be0", "#e0a060", "#5fc9b8", "#e08fc0"];

export function platsfarg(nr: number): string {
  return farger[((nr % farger.length) + farger.length) % farger.length];
}
