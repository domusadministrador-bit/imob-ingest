import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

// No desenvolvimento, o Vite (porta 5173) repassa à API Go o que não é da SPA.
// Mesma origem, sem CORS. Em produção, o binário Go serve a SPA embutida.
const api = "http://localhost:8080";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    proxy: {
      "/api": api,
      "/healthz": api,
      "/readyz": api,
      "/robo": api,
    },
  },
  build: {
    // O Go embute esta pasta no binário (internal/platform/webui, tag embedspa).
    outDir: "../internal/platform/webui/dist",
    emptyOutDir: true,
    // O pedaço do mapa (MapLibre) passa de 1 MB e carrega à parte, sob demanda.
    chunkSizeWarningLimit: 1200,
  },
});
