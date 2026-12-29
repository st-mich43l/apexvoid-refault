import { Panel } from "../ui/Panel";

const RUNS = ["01:00", "01:02", "01:04", "01:06", "01:08"];

/** Two traces from the first lab: what the job says, and what it wrote. */
export function Trace() {
  return (
    <figure className="trace-figure">
      <Panel tone="graphite">
        <p className="visually-hidden">
          Two traces over ten minutes. The backup job reports completed at each of its five runs, two minutes apart, while the size of every file stays at 0 bytes.
        </p>
        <div className="trace" aria-hidden="true">
          <span className="trace-name">Job says</span>
          {RUNS.map((run) => <span key={run} className="beat beat-job">completed</span>)}
          <span className="trace-name">File size</span>
          {RUNS.map((run) => <span key={run} className="beat beat-file">0 bytes</span>)}
          <span className="trace-name" />
          {RUNS.map((run) => <span key={run} className="beat beat-time">{run}</span>)}
        </div>
        <figcaption>From the first lab, Backups that never ran.</figcaption>
      </Panel>
    </figure>
  );
}
