import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The screens of `refault ui`. A separate build from the public website, so that
// none of this is published there. The result is committed and embedded in the
// binary, so that `go install` needs no Node.
export default defineConfig({
  root: "ui",
  publicDir: false,
  plugins: [react()],
  build: { outDir: "../../internal/ui/dist", emptyOutDir: true },
});
