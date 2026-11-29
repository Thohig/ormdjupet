/// <reference types="vite/client" />
// Vite tar hand om import av stilar och ger import.meta.env.

// VERSION är byggets versionsnummer (vite.config.ts), för filerna som inte
// får hashade namn: workern laddar wasm_exec.js och spelet med det.
declare const __VERSION__: string;
