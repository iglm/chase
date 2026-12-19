// Pruebas de la detección de equipo de docs/descargar.html.
// Correr: node scripts/descargar.test.mjs  (sin dependencias)
import { createRequire } from "node:module";
import assert from "node:assert";
const require = createRequire(import.meta.url);
const { detectar, formatoTamano, CATALOGO, RESPALDO } =
  require("../docs/assets/descargar.js");

let n = 0;
const caso = (nombre, entrada, esperado) => {
  const r = detectar(entrada);
  for (const [k, v] of Object.entries(esperado))
    assert.deepStrictEqual(r[k], v, `${nombre}: ${k} = ${r[k]}, esperaba ${v}`);
  n++;
};

caso("windows", { ua: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)" },
  { sistema: "windows", principal: "windows" });
caso("android", { ua: "Mozilla/5.0 (Linux; Android 14; Pixel 8)" },
  { sistema: "android", principal: "apk", alternativas: ["termux"] }); // APK publicado; Termux alternativa
caso("iphone", { ua: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)" },
  { sistema: "ios", principal: null });
caso("mac arm confirmado", { ua: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
  plataforma: "macOS", arquitectura: "arm" },
  { sistema: "macos", principal: "macosArm" });
caso("mac intel confirmado", { ua: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
  plataforma: "macOS", arquitectura: "x86" },
  { sistema: "macos", principal: "macosIntel" });
caso("mac sin arquitectura: ofrece los dos, no adivina",
  { ua: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)" },
  { sistema: "macos", principal: "macosArm", alternativas: ["macosIntel"], archIncierta: true });
caso("linux x86_64", { ua: "Mozilla/5.0 (X11; Linux x86_64)" },
  { sistema: "linux", principal: "linuxAmd64" });
caso("linux arm64", { ua: "Mozilla/5.0 (X11; Linux aarch64)" },
  { sistema: "linux", principal: "linuxArm64" });
caso("linux armv7", { ua: "Mozilla/5.0 (X11; Linux armv7l)" },
  { sistema: "linux", principal: "linuxArmv7" });
caso("desconocido", { ua: "curl/8.0" }, { sistema: "desconocido", principal: null });

// Todo el catálogo tiene tamaño de respaldo fechado (la página nunca
// muestra un botón sin versión/fecha/tamaño aunque no haya internet).
for (const [clave, archivo] of Object.entries(CATALOGO))
  assert.ok(RESPALDO.tamanos[archivo] > 0, `sin tamaño de respaldo: ${clave} ${archivo}`);
assert.match(RESPALDO.version, /^v\d+\.\d+(\.\d+)?$/);
assert.match(RESPALDO.fecha, /^\d{4}-\d{2}-\d{2}$/);

assert.strictEqual(formatoTamano(6092259, "es"), "5,8 MB");
assert.strictEqual(formatoTamano(6092259, "en"), "5.8 MB");
assert.strictEqual(formatoTamano(29071182, "es"), "28 MB");
assert.strictEqual(formatoTamano(0, "es"), "");

console.log(`descargar.test.mjs: ${n} casos de detección + catálogo/respaldo OK`);
