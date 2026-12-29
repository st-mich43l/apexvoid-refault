import { useEffect } from "react";
import { findLab } from "./labs";
import { Home } from "./pages/Home";
import { LabPage } from "./pages/LabPage";
import { NotFound } from "./pages/NotFound";

export const REPO = "https://github.com/st-mich43l/apexvoid-refault";

export function App() {
  const path = window.location.pathname.replace(/\/+$/, "") || "/";
  const lab = path.startsWith("/labs/") ? findLab(path.slice("/labs/".length)) : undefined;

  // The page renders after the browser has looked for a #fragment, so look again.
  useEffect(() => {
    if (window.location.hash) document.getElementById(window.location.hash.slice(1))?.scrollIntoView();
  }, []);

  return (
    <>
      <a className="skip" href="#content">Skip to content</a>
      <header className="wrap bar">
        <a className="wordmark" href="/">Refault</a>
        <nav aria-label="Main">
          <a href="/#labs">Labs</a>
          <a href={REPO}>GitHub</a>
        </nav>
      </header>
      <main id="content" tabIndex={-1}>{path === "/" ? <Home /> : lab ? <LabPage lab={lab} /> : <NotFound />}</main>
      <footer className="wrap">
        <p>Labs are inspired by public post-mortems and are not endorsed by the companies involved.</p>
      </footer>
    </>
  );
}
