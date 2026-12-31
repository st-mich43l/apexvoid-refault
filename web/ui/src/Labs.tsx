import { useEffect } from "react";
import { Button } from "../../src/ui/Button";
import { RuledList } from "../../src/ui/RuledList";
import type { Job, Summary } from "./api";
import { JobOutput } from "./bits";

export function Labs({ labs, active, job, onStart }: { labs: Summary[]; active: string; job: Job | null; onStart: (id: string) => void }) {
  useEffect(() => {
    document.title = "Labs | Refault";
  }, []);
  const title = (id: string) => labs.find((one) => one.id === id)?.title ?? id;
  const shown = job && (job.running || job.error);

  return (
    <main id="main" tabIndex={-1} className="wrap picker">
      <header>
        <h1>Refault</h1>
        <p className="lead">Choose a lab. It runs in Docker on this computer, and your files stay here.</p>
      </header>
      {shown && <JobOutput job={job} title={title(job.lab)} />}
      <RuledList items={labs} itemKey={(lab) => lab.id}>
        {(lab) => (
          <div className="pick">
            <div>
              <h2>{lab.title}</h2>
              <p className="muted">{lab.summary}</p>
              <p className="facts">
                <span>{lab.track}</span>
                <span>{lab.level}</span>
                <span>about {lab.minutes} min</span>
                <span>{lab.memory} MB of memory</span>
                {lab.elevated && <span>needs wide permissions</span>}
              </p>
              <p className="progress">{lab.progress}{lab.id === active && ", your current lab"}</p>
            </div>
            <div className="buttons">
              {lab.id === active && <Button href="#">Open</Button>}
              <button type="button" className={lab.id === active ? "button button-secondary" : "button"} disabled={job?.running} onClick={() => onStart(lab.id)} aria-label={`Start ${lab.title}`}>Start</button>
            </div>
          </div>
        )}
      </RuledList>
    </main>
  );
}
