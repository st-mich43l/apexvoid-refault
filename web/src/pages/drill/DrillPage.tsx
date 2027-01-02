import { useEffect, useState } from "react";
import { answer, design as designs, hints } from "virtual:drill";
import type drills from "virtual:drills";
import { Drill, type Does } from "../../drill/Drill";
import * as rules from "../../drill/rules.ts";
import type { DrillProgress } from "../../drill/rules.ts";
import type { Design } from "../../drill/model.ts";
import { store, usePracticeData } from "../../practiceData";
import { CommandBlock } from "../../ui/CommandBlock";
import { Panel } from "../../ui/Panel";
import "../practice.css";
import "../../drill/drill.css";
import "./pages.css";

const nothing = rules.begin();

export default function DrillPage({ drill }: { drill: (typeof drills)[number] }) {
  const progress = usePracticeData().drills?.[drill.id] ?? nothing;
  const [loaded, setLoaded] = useState<{ task: string; design: Design }>();
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    document.title = `${drill.title} | Refault`;
    designs[drill.id]().then((found) => setLoaded(found.default), () => setFailed(true));
  }, [drill]);

  /** Applies a rule to the saved progress, and returns what the rule says. */
  const act = <T,>(rule: (progress: DrillProgress) => T): T => {
    let result: T;
    store.update((data) => {
      const one = ((data.drills ??= {})[drill.id] ??= rules.begin());
      result = rule(one);
      one.at = Date.now();
    });
    return result!;
  };

  // This site marks in the browser, and keeps progress there.
  const does = (design: Design): Does => ({
    toggle: (id, on) => act((p) => (on ? void rules.choose(design, p, id) : rules.undo(design, p, id))),
    explain: (id, because) => act((p) => rules.explain(p, id, because)),
    check: (made) => {
      const judged = rules.judge(design, made);
      if (judged.passed) act(rules.recordPass);
      return { ...judged, made };
    },
    hint: () => act((p) => void rules.hint(p, drill.hints)),
    sawExample: () => act(rules.showSolution),
    reset: () => store.update((data) => void delete data.drills?.[drill.id]),
  });

  return (
    <article>
      <header className="wrap lab-head">
        <p><a className="text-link" href="/drills">All drills</a></p>
        <h1>{drill.title}</h1>
        <p className="lead">{drill.summary}</p>
        <p className="muted">Architecture, {drill.level}, about {drill.minutes} minutes</p>
      </header>
      {loaded ? (
        <Drill
          task={loaded.task}
          design={loaded.design}
          hints={drill.hints}
          progress={progress}
          does={does(loaded.design)}
          loadHints={hints[drill.id]}
          loadAnswer={answer[drill.id]}
        />
      ) : (
        <p className="wrap" role={failed ? "alert" : "status"}>{failed ? "The design could not be loaded. Reload the page and try again." : "Loading the design."}</p>
      )}
      <div className="wrap drills-more">
        <Panel tone="graphite">
          <h2>Or on the command line</h2>
          <CommandBlock lines={[`refault drill start ${drill.id}`, "refault drill show"]} />
        </Panel>
      </div>
    </article>
  );
}
