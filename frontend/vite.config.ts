import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  build: {
    outDir: "build"
  },
  server: {
    proxy: {
      "/api": "http://127.0.0.1:63382",
      "/healthz": "http://127.0.0.1:63382",
      "/install-agent.sh": "http://127.0.0.1:63382",
      "/agent": "http://127.0.0.1:63382"
    }
  }
});
