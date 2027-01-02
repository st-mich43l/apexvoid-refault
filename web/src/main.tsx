import "@fontsource-variable/archivo/wdth.css";
import "@fontsource/commit-mono/400.css";
import "./ui/tokens.css";
import "./ui/components.css";
import "./style.css";
import "./site.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
