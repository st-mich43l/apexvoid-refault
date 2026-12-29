import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { preloadFonts } from "./preload-fonts";
import { publicLabs } from "./public-labs";

export default defineConfig({
  plugins: [react(), preloadFonts(), publicLabs()],
  server: { fs: { allow: [".."] } }, // Lab content lives in ../labs.
});
