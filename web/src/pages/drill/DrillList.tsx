import { useEffect } from "react";
import drills from "virtual:drills";
import { usePracticeData } from "../../practiceData";
import { CommandBlock } from "../../ui/CommandBlock";
import { GROUPS } from "../../ui/levels";
import { Panel } from "../../ui/Panel";
import { RuledList } from "../../ui/RuledList";
import "../../ui/groups.css";
import "../home.css";
import "../practice.css";
import "./pages.css";
import { PracticeData } from "../PracticeData";

export function DrillList() {
  const progress = usePracticeData().drills ?? {};
  useEffect(() => {
    document.title = "Drills | Refault";
  }, []);

  return (
    <>
      <header className="wrap lab-head">
        <h1>Drills</h1>
        <p className="lead">Short exercises about one skill, with no incident around them. Here you correct a system design, and fixed scenarios are worked out on a simplified model of it.</p>
      </header>
      <section className="wrap catalogue drills" aria-label="Architecture drills">
        {GROUPS.map(([level]) => {
          const rows = drills.filter((drill) => drill.level === level);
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
                    <span className="row-time">{drill.minutes} min</span>
                  </a>
                )}
              </RuledList>
            </section>
          );
        })}
      </section>
      <div className="wrap drills-more">
        <Panel tone="graphite">
          <h2>Code and testing drills</h2>
          <p>These run your code, so they run on your computer, in a container with no network.</p>
          <CommandBlock lines={["refault drill list"]} />
        </Panel>
        <PracticeData />
      </div>
    </>
  );
}
