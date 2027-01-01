import { useEffect, useState } from "react";
import { Button } from "../../src/ui/Button";
import { GROUPS, TRACKS, trackName } from "../../src/ui/levels";
import { RuledList } from "../../src/ui/RuledList";
import { Segmented } from "../../src/ui/Segmented";
import type { Job, Summary } from "./api";
import { JobOutput } from "./bits";

export function Labs({ labs, active, job, onStart }: { labs: Summary[]; active: string; job: Job | null; onStart: (id: string) => void }) {
  const [track, setTrack] = useState("all");
  useEffect(() => {
    document.title = "Labs | Refault";
  }, []);
  const title = (id: string) => labs.find((one) => one.id === id)?.title ?? id;
  const shown = job && (job.running || job.error);
  const tracks = [["all", "All"], ...TRACKS.map((one) => [one, trackName[one]] as const)] as const;
  const listed = track === "all" ? labs : labs.filter((lab) => lab.track === track);

  return (
    <>
      <header className="wrap bar"><a className="wordmark" href="#labs">Refault</a></header>
      <main id="main" tabIndex={-1} className="wrap picker">
        <div className="catalogue-head">
          <div>
            <h1>Choose a lab</h1>
            <p className="lead">It runs in Docker on this computer, and your files stay here.</p>
          </div>
          <Segmented label="Filter by track" options={tracks} value={track} onChange={setTrack} />
        </div>
        {shown && <JobOutput job={job} title={title(job.lab)} />}
        {GROUPS.map(([level, about]) => {
          const rows = listed.filter((lab) => lab.level === level).sort((a, b) => a.minutes - b.minutes);
          if (rows.length === 0) return null;
          return (
            <section className="group" key={level} aria-labelledby={`level-${level}`}>
              <header>
                <h2 id={`level-${level}`}>{level}</h2>
                <p>{about}</p>
              </header>
              <RuledList items={rows} itemKey={(lab) => lab.id}>
                {(lab) => (
                  <div className="pick">
                    <div>
                      <h3>{lab.title}</h3>
                      <p className="muted">{lab.summary}</p>
                      <p className="facts">
                        <span>{trackName[lab.track]}</span>
                        <span>about {lab.minutes} min</span>
                        <span>{lab.memory} MB of memory</span>
                        {lab.elevated && <span>needs wide permissions</span>}
                      </p>
                      <p className="progress">{lab.progress}{lab.id === active && ", your current lab"}</p>
                    </div>
                    <div className="buttons">
                      {lab.id === active && <Button href="#">Open</Button>}
                      <button type="button" className="button button-secondary" disabled={job?.running} onClick={() => onStart(lab.id)} aria-label={`Start ${lab.title}`}>Start</button>
                    </div>
                  </div>
                )}
              </RuledList>
            </section>
          );
        })}
      </main>
    </>
  );
}
