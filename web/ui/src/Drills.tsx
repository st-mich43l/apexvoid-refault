import { useCallback, useEffect, useState } from "react";
import { GROUPS } from "../../src/ui/levels";
import { RuledList } from "../../src/ui/RuledList";
import { Segmented } from "../../src/ui/Segmented";
import { get, why, type DrillSummary, type DrillView, type Job } from "./api";
import { Bar } from "./bits";
import { DesignRoom } from "./DesignRoom";
import { DrillRoom } from "./DrillRoom";

const KINDS = [["all", "All"], ["code", "Code"], ["testing", "Testing"], ["architecture", "Architecture"]] as const;

export const about = (drill: DrillSummary) =>
  [KINDS.find(([kind]) => kind === drill.kind)![1], drill.language, drill.level, `about ${drill.minutes} min`].filter(Boolean).join(", ");

export function Drills({ tick }: { tick: number }) {
  const [drills, setDrills] = useState<DrillSummary[]>();
  const [error, setError] = useState("");
  const [kind, setKind] = useState<(typeof KINDS)[number][0]>("all");
  useEffect(() => {
    document.title = "Drills | Refault";
  }, []);
  useEffect(() => {
    get<{ drills: DrillSummary[] }>("/api/drills").then((found) => (setDrills(found.drills), setError("")), (caught) => setError(why(caught)));
  }, [tick]);
  const listed = (drills ?? []).filter((drill) => kind === "all" || drill.kind === kind);

  return (
    <>
      <Bar at="drills" />
      <main id="main" tabIndex={-1} className="wrap picker">
        <div className="catalogue-head">
          <div>
            <h1>Choose a drill</h1>
            <p className="lead">A short exercise about one skill. Your code runs in a container on this computer, with no network.</p>
          </div>
          <Segmented label="Filter by kind" options={KINDS} value={kind} onChange={setKind} />
        </div>
        {error && <p className="problem" role="alert">{error}</p>}
        {!drills && !error && <p role="status">Loading.</p>}
        {GROUPS.map(([level]) => {
          const rows = listed.filter((drill) => drill.level === level).sort((a, b) => a.minutes - b.minutes);
          if (rows.length === 0) return null;
          return (
            <section className="group" key={level} aria-labelledby={`level-${level}`}>
              <header><h2 id={`level-${level}`}>{level}</h2></header>
              <RuledList items={rows} itemKey={(drill) => drill.id}>
                {(drill) => (
                  <div className="pick">
                    <div>
                      <h3>{drill.title}</h3>
                      <p className="muted">{drill.summary}</p>
                      <p className="facts"><span>{about(drill)}</span></p>
                      <p className="progress">{drill.progress}</p>
                    </div>
                    <a className="button button-secondary" href={`#drills/${drill.id}`} aria-label={`Open ${drill.title}`}>Open</a>
                  </div>
                )}
              </RuledList>
            </section>
          );
        })}
        {drills && listed.length === 0 && <p>No drill of this kind.</p>}
      </main>
    </>
  );
}

/** One drill. An architecture drill has no files, so it has a screen of its own. */
export function DrillPage({ id, job, tick, onJob }: { id: string; job: Job | null; tick: number; onJob: (job: Job) => void }) {
  const [drill, setDrill] = useState<DrillView>();
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try {
      const found = await get<DrillView>(`/api/drill?id=${encodeURIComponent(id)}`);
      setDrill(found);
      setError("");
      return found;
    } catch (caught) {
      setError(why(caught));
    }
  }, [id]);
  useEffect(() => void load(), [load, tick]);
  useEffect(() => {
    if (drill) document.title = `${drill.title} | Refault`;
  }, [drill?.title]);

  if (!drill) {
    return (
      <>
        <Bar at="drills" />
        <main id="main" tabIndex={-1} className="wrap">{error ? <p role="alert">{error}</p> : <p role="status">Loading the drill.</p>}</main>
      </>
    );
  }
  const shared = { drill, job, load, lost: error };
  return drill.kind === "architecture" ? <DesignRoom {...shared} /> : <DrillRoom {...shared} tick={tick} onJob={onJob} />;
}
