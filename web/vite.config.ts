import { writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const outDir = fileURLToPath(new URL("../internal/api/ui/dist", import.meta.url));

// The Go backend embeds outDir. emptyOutDir removes the tracked placeholder,
// so it is written again after every build.
export default defineConfig({
  base: "/ui/",
  plugins: [
    react(),
    { name: "keep-placeholder", closeBundle: () => writeFileSync(outDir + "/.gitkeep", "") },
  ],
  build: {
    outDir,
    emptyOutDir: true,
    sourcemap: false,
    modulePreload: { polyfill: false },
  },
  server: { strictPort: true },
});
