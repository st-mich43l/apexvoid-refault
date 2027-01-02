import { lazy, Suspense, useEffect } from "react";
import drills from "virtual:drills";
import { findLab } from "./labs";
import { Home } from "./pages/Home";
import { Install } from "./pages/Install";
import { LabPage } from "./pages/LabPage";
import { NotFound } from "./pages/NotFound";

export const REPO = "https://github.com/st-mich43l/apexvoid-refault";

// Practice material loads only on its own pages.
const CasePage = lazy(() => import("./pages/case/CasePage"));
const InterviewPage = lazy(() => import("./pages/interview/InterviewPage"));
const DrillPage = lazy(() => import("./pages/drill/DrillPage"));
const DrillList = lazy(() => import("./pages/drill/DrillList").then((m) => ({ default: m.DrillList })));

export function App() {
  const path = window.location.pathname.replace(/\/+$/, "") || "/";
  const [, id, investigate] = /^\/labs\/([a-z0-9-]+)(\/investigate)?$/.exec(path) ?? [];
  const lab = id ? findLab(id) : undefined;
  const drill = drills.find((one) => path === `/drills/${one.id}`);
  const investigating = Boolean(lab && investigate && lab.investigate); // A case fills the window with its own header.

  // The page renders after the browser has looked for a #fragment, so look again.
  useEffect(() => {
    if (window.location.hash) document.getElementById(window.location.hash.slice(1))?.scrollIntoView();
  }, []);

  return (
    <>
      <a className="skip" href="#content">Skip to content</a>
      {!investigating && (
        <header className="wrap bar">
          <a className="wordmark" href="/">Refault</a>
          <nav aria-label="Main">
            <a className="nav-labs" href="/#labs">Labs</a>
            <a href="/drills" aria-current={path === "/drills" ? "page" : undefined}>Drills</a>
            <a href="/interview" aria-current={path === "/interview" ? "page" : undefined}>Interview</a>
            <a href={REPO}>GitHub</a>
          </nav>
        </header>
      )}
      <main id="content" tabIndex={-1}>
        <Suspense fallback={<p className="wrap lab-head">Loading.</p>}>
          {path === "/" ? <Home /> : path === "/interview" ? <InterviewPage /> : path === "/install" ? <Install /> : path === "/drills" ? <DrillList /> : drill ? <DrillPage drill={drill} /> : investigating ? <CasePage lab={lab!} /> : lab && !investigate ? <LabPage lab={lab} /> : <NotFound />}
        </Suspense>
      </main>
      {!investigating && (
        <footer className="wrap">
          <p>Labs are inspired by public post-mortems and are not endorsed by the companies involved.</p>
        </footer>
      )}
    </>
  );
}
