import type { Design } from "./model.ts";
import { chosen, needs, type DrillProgress } from "./rules.ts";

const points = (n: number) => `${n} ${n === 1 ? "point" : "points"}`;

/** The changes a learner may make, as check boxes, each made one with a sentence on what it gives up. */
export function Changes({ design, progress, onToggle, onExplain }: {
  design: Design;
  progress: DrillProgress;
  onToggle: (id: string, made: boolean) => void;
  onExplain: (id: string, because: string) => void;
}) {
  const made = chosen(design, progress);
  const spent = design.changes.reduce((total, c) => total + (made.includes(c.id) ? c.cost : 0), 0);
  return (
    <fieldset className="changes">
      <legend>Changes you can make</legend>
      <p className="changes-spent" role="status">
        <strong>{spent} of {design.budget} points spent</strong>{spent > design.budget && ". Over the budget: a design that costs this much does not pass."}
      </p>
      <ul className="ruled">
        {design.changes.map((change) => {
          const on = made.includes(change.id);
          const missing = needs(design, made, change.id);
          const blocked = !on && missing.length > 0;
          const text = (id: string) => design.changes.find((c) => c.id === id)!.text;
          return (
            <li key={change.id} className={on ? "is-made" : undefined}>
              <label className="change">
                <input type="checkbox" checked={on} disabled={blocked} aria-describedby={blocked ? `needs-${change.id}` : undefined} onChange={() => onToggle(change.id, !on)} />
                <span className="change-text">{change.text}</span>
                <span className="change-cost">{points(change.cost)}</span>
              </label>
              {blocked && <p className="change-needs" id={`needs-${change.id}`}>First make: {missing.map(text).join("; ")}</p>}
              {on && (
                <div className="field">
                  <label htmlFor={`because-${change.id}`}>What does it give up?<span className="visually-hidden"> {change.text}</span></label>
                  <input id={`because-${change.id}`} type="text" maxLength={300} value={progress.choices.find((c) => c.id === change.id)!.because} onChange={(event) => onExplain(change.id, event.target.value)} />
                </div>
              )}
            </li>
          );
        })}
      </ul>
    </fieldset>
  );
}
