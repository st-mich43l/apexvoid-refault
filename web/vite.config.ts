import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { publicLabs } from "./public-labs";

export default defineConfig({
  plugins: [react(), publicLabs()],
  server: { fs: { allow: [".."] } }, // Lab content lives in ../labs.
});
