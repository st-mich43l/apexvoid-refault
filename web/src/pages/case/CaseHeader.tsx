import type { ReactNode } from "react";
import type { Lab } from "../../labs";

/** The one header of a case: back to the labs, the title, the steps and the lab. */
export function CaseHeader({ lab, children }: { lab: Lab; children?: ReactNode }) {
  return (
    <header className="case-header">
      <a className="case-back" href="/#labs">Labs</a>
      <h1>{lab.title}</h1>
      {children}
      <a className="case-about" href={`/labs/${lab.id}`}>About this lab</a>
    </header>
  );
}

const NAMES = ["Evidence", "Prediction", "Cause", "Prevention"];

/**
 * Where the learner is among the four steps, and the way back to one. A step is
 * told apart by its words and the shape of its bar, never by colour alone.
 */
export function StepNav({ view, done, reachable, onChoose }: { view: number | "review"; done: boolean[]; reachable: boolean[]; onChoose: (step: number) => void }) {
  return (
    <ol className="case-steps" aria-label="Steps">
      {NAMES.map((name, index) => {
        const current = view === index + 1;
        const label = <span className="case-step-name">{done[index] && <span aria-hidden="true">✓ </span>}{name}</span>;
        const state = [done[index] && "is-done", current && "is-current"].filter(Boolean).join(" ");
        return (
          <li key={name} className={state || undefined}>
            {reachable[index]
              ? <button type="button" className="case-step" aria-current={current ? "step" : undefined} aria-label={done[index] ? `${name}, done` : name} onClick={() => onChoose(index + 1)}>{label}</button>
              : <span className="case-step">{label}<span className="visually-hidden">, not yet</span></span>}
          </li>
        );
      })}
    </ol>
  );
}
