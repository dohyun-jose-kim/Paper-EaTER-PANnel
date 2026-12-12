import { cpSync, mkdirSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const outDir = fileURLToPath(new URL("../internal/api/ui/dist", import.meta.url));
const pdfjs = fileURLToPath(new URL("./node_modules/pdfjs-dist", import.meta.url));

// The Go backend embeds outDir. After each build: copy the PDF.js data files
// that pdf.js fetches at run time (character maps, standard fonts, the
// no-WebAssembly image decoders), and restore the tracked placeholder that
// emptyOutDir removed.
function finish() {
  for (const dir of ["cmaps", "standard_fonts"]) cpSync(`${pdfjs}/${dir}`, `${outDir}/pdfjs/${dir}`, { recursive: true });
  mkdirSync(`${outDir}/pdfjs/wasm`, { recursive: true });
  for (const f of ["openjpeg_nowasm_fallback.js", "jbig2_nowasm_fallback.js"]) cpSync(`${pdfjs}/wasm/${f}`, `${outDir}/pdfjs/wasm/${f}`);
  cpSync(`${pdfjs}/LICENSE`, `${outDir}/pdfjs/LICENSE`);
  writeFileSync(`${outDir}/.gitkeep`, "");
}

export default defineConfig({
  base: "/ui/",
  plugins: [react(), { name: "finish-ui-dist", closeBundle: finish }],
  build: {
    outDir,
    emptyOutDir: true,
    sourcemap: false,
    modulePreload: { polyfill: false },
  },
  server: { strictPort: true },
});
