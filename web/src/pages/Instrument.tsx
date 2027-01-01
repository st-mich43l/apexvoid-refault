import { useRef, useState, type KeyboardEvent } from "react";
import runs from "virtual:runs"; // Recorded output only: see case-content.ts.

/** What the job said in each run, and what it wrote. */
export function Instrument() {
  const [chosen, setChosen] = useState(2);
  const buttons = useRef<(HTMLButtonElement | null)[]>([]);
  const run = runs[chosen];

  const move = (event: KeyboardEvent) => {
    const to = { ArrowLeft: chosen - 1, ArrowRight: chosen + 1, Home: 0, End: runs.length - 1 }[event.key];
    if (to === undefined) return;
    event.preventDefault();
    const next = Math.min(Math.max(to, 0), runs.length - 1);
    setChosen(next);
    buttons.current[next]?.focus();
  };

  return (
    <div className="instrument">
      <div className="instrument-names" aria-hidden="true">
        <span>Job says</span>
        <span>File size</span>
      </div>
      <div className="instrument-runs" role="group" aria-label="Five recorded runs of a backup job">
        {runs.map((one, index) => (
          <button
            key={one.line}
            type="button"
            ref={(button) => { buttons.current[index] = button; }}
            aria-pressed={index === chosen}
            aria-label={`Run at ${one.time} UTC: completed, ${one.bytes} bytes`}
            onClick={() => setChosen(index)}
            onFocus={() => setChosen(index)}
            onKeyDown={move}
          >
            <i className="instrument-job" />
            <i className="instrument-file" />
            <span>{one.time}</span>
          </button>
        ))}
      </div>
      <dl className="instrument-read" aria-live="polite">
        <div>
          <dt>What the job said</dt>
          <dd><code>{run.line}</code></dd>
        </div>
        <div>
          <dt>What it wrote</dt>
          <dd><code className="instrument-size">{run.bytes} bytes</code></dd>
        </div>
      </dl>
    </div>
  );
}
