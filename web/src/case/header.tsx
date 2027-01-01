// The one header of a lab being worked on, shared by the website's case page and
// `refault ui`: the way back, the title, the steps and what else the page offers.
import type { ReactNode } from "react";

export function CaseHeader({ back, title, end, children }: { back: { href: string; label: string }; title: string; end?: ReactNode; children?: ReactNode }) {
  return (
    <header className="case-header">
      <a className="case-back" href={back.href}>{back.label}</a>
      <h1>{title}</h1>
      {children}
      {end && <div className="case-end">{end}</div>}
    </header>
  );
}

/**
 * Where the learner is among the steps, and the way to another. A step is told
 * apart by its words and the shape of its bar, never by colour alone.
 */
export function StepNav({ names, view, done, reachable, onChoose }: {
  names: readonly string[];
  view: number | "review";
  done: boolean[];
  reachable: boolean[];
  onChoose: (step: number) => void;
}) {
  return (
    <ol className="case-steps" aria-label="Steps">
      {names.map((name, index) => {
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
