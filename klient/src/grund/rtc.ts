// WebRTC mellan skalet och spelarna som kommer med länken.
// Skalet (skal.ts) och spelarsidorna (natet.ts) går in i samma rum
// med rumskoden och nyckeln från länken. Trystero hittar varandra genom
// publika Nostr-reläer och kopplar sedan webbläsarna direkt med WebRTC.
// Nyckeln krypterar utbytet, så reläerna ser aldrig spelet.
import { joinRoom } from "trystero";

// Ett meddelande är samma slags objekt som går över BroadcastChannel.
export type Meddelande = Record<string, unknown>;

export type Rum = {
  // skickar till en i rummet, eller till alla när till saknas
  skicka: (m: Meddelande, till?: string) => void;
  vidMeddelande: (fn: (m: Meddelande, fran: string) => void) => void;
  vidNy: (fn: (vem: string) => void) => void;
  vidBorta: (fn: (vem: string) => void) => void;
  lamna: () => void;
};

export type Rumsval = {
  app: string; // spelets namn; två spel hör aldrig varandra
  relaer: string[]; // Nostr-reläerna
  // iceServrar läggs till Trysteros förvalda STUN-servrar, till exempel en
  // TURN-server senare (docs/grunden.md, Senare). Tom i dag.
  iceServrar?: RTCIceServer[];
};

export function rum(kod: string, nyckel: string, val: Rumsval): Rum {
  const room = joinRoom(
    {
      appId: val.app,
      password: nyckel,
      relayConfig: { urls: val.relaer },
      ...(val.iceServrar?.length ? { rtcConfig: { iceServers: val.iceServrar } } : {}),
    },
    kod,
  );
  const action = room.makeAction<string>("grund");
  return {
    skicka(m, till) {
      action.send(JSON.stringify(m), till ? { target: till } : undefined).catch(() => {});
    },
    vidMeddelande(fn) {
      action.onMessage((data, ctx) => {
        let m: unknown;
        try {
          m = JSON.parse(String(data));
        } catch {
          return;
        }
        if (m && typeof m === "object" && !Array.isArray(m)) fn(m as Meddelande, ctx.peerId);
      });
    },
    vidNy(fn) {
      room.onPeerJoin((ctx) => fn(ctx.peerId));
    },
    vidBorta(fn) {
      room.onPeerLeave((ctx) => fn(ctx.peerId));
    },
    lamna() {
      room.leave().catch(() => {});
    },
  };
}

// slump ger en slumpad kod med bokstäver och siffror som går att skriva i
// en adress.
export function slump(langd: number): string {
  const tecken = "abcdefghijkmnpqrstuvwxyz23456789";
  const bytes = new Uint8Array(langd);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => tecken[b % tecken.length]).join("");
}
