import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { caseContent } from "./case-content";
import { drillContent } from "./drill-content";
import { interviewContent } from "./interview-content";
import { preloadFonts } from "./preload-fonts";
import { publicLabs } from "./public-labs";

export default defineConfig({
  plugins: [react(), preloadFonts(), publicLabs(), interviewContent(), caseContent(), drillContent()],
  build: { manifest: "manifest.json" }, // The spoiler test reads which files load first.
  server: { fs: { allow: [".."] } }, // Lab content lives in ../labs and ../interviews.
});
