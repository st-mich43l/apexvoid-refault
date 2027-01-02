import { useEffect, useState } from "react";
import drills from "virtual:drills";
import { usePracticeData } from "../../practiceData";
import { GROUPS } from "../../ui/levels";
import { RuledList } from "../../ui/RuledList";
import { Segmented } from "../../ui/Segmented";
import "../../ui/groups.css";
import "../home.css";
import "../practice.css";
import "./pages.css";
import { PracticeData } from "../PracticeData";

const KINDS = [["all", "All"], ["code", "Code"], ["testing", "Testing"], ["architecture", "Architecture"]] as const;
const LANGUAGES = { go: "Go", python: "Python" };

/** "Go code", "Python testing" or "Architecture". */
export const kindOf = ({ kind, language }: (typeof drills)[number]) => (language ? `${LANGUAGES[language]} ${kind}` : "Architecture");

export function DrillList() {
  const progress = usePracticeData().drills ?? {};
  const [kind, setKind] = useState<(typeof KINDS)[number][0]>("all");
  const listed = drills.filter((drill) => kind === "all" || drill.kind === kind);
  useEffect(() => {
    document.title = "Drills | Refault";
  }, []);

  return (
    <>
      <header className="wrap lab-head">
        <h1>Drills</h1>
        <p className="lead">Short exercises about one skill, with no incident around them. Architecture drills run here, on a simplified model. Code and testing drills run your code, so they run on your computer.</p>
        <div className="drills-filter"><Segmented label="Filter by kind" options={KINDS} value={kind} onChange={setKind} /></div>
      </header>
      <section className="wrap catalogue drills" aria-label="Drills">
        {GROUPS.map(([level]) => {
          const rows = listed.filter((drill) => drill.level === level);
          if (rows.length === 0) return null;
          return (
            <section className="group" key={level} aria-labelledby={`level-${level}`}>
              <header><h2 id={`level-${level}`}>{level}</h2></header>
              <RuledList items={rows} itemKey={(drill) => drill.id}>
                {(drill) => (
                  <a className="row" href={`/drills/${drill.id}`}>
                    <span className="row-title">{drill.title}</span>
                    <span className="row-summary">{drill.summary}</span>
                    {progress[drill.id]?.outcome && <span className="row-state is-done">Passed</span>}
                    <span className="row-track">{kindOf(drill)}</span>
                    <span className="row-time">{drill.minutes} min</span>
                  </a>
                )}
              </RuledList>
            </section>
          );
        })}
      </section>
      <div className="wrap drills-more">
        <PracticeData />
      </div>
    </>
  );
}
