import { defineConfig } from "vite";

export default defineConfig({
  build: {
    outDir: "server/assets/dist",
    rollupOptions: {
      input: "frontend/main.tsx",
      output: { entryFileNames: "app.js" },
    },
  },
});
