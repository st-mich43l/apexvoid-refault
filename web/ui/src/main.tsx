import "@fontsource-variable/archivo/wdth.css";
import "@fontsource/commit-mono/400.css";
import "../../src/ui/tokens.css";
import "../../src/ui/components.css";
import "../../src/style.css";
import "../../src/pages/practice.css";
import "../../src/pages/case/case.css";
import "../../src/case/workspace.css";
import "../../src/ui/groups.css";
import "../../src/drill/drill.css";
import "./ui.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
