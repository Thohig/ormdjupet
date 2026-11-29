# Licenserna för det som byggs in

Djupet har MIT-licens (`LICENSE` i roten). Det som byggs in i sidorna har
egna licenser, som alla är MIT. Licenstexterna står här, och Vite lägger
dem också först i de byggda skripten (`klient/vite.config.ts`).

| Paket | Webbplats | Licens | Används |
| --- | --- | --- | --- |
| Three.js | <https://threejs.org> | [three.js.txt](three.js.txt) | Kameran i grunden, och kartan från steg 4 |
| Trystero | <https://github.com/dmotz/trystero> | [trystero.txt](trystero.txt) | WebRTC mellan spelledaren och den andra |
| noble-secp256k1 | <https://github.com/paulmillr/noble-secp256k1> | [noble-secp256k1.txt](noble-secp256k1.txt) | Byggs in av Trystero för Nostr |

Byts en version, eller kommer ett nytt paket in, ska licenstexten här
bytas eller läggas till.
