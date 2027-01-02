// An architecture drill: read the design, change it, check it. It keeps nothing
// itself, so that the website and `refault ui` can each keep progress their way.
import { marked } from "marked";
import { useEffect, useRef, useState } from "react";
import { Button } from "../ui/Button";
import { Changes } from "./Changes";
import { DesignView } from "./DesignView";
import { ModelRules } from "./ModelRules";
import type { Design } from "./model.ts";
import * as rules from "./rules.ts";
import type { DrillProgress, Judged } from "./rules.ts";

type Loader<T> = () => Promise<{ default: T }>;
export type Answer = { reference: string[]; why: string };

/** Something that loads when it is first needed, and can be tried again. */
function useAsked<T>(load: Loader<T>, wanted: boolean) {
  const [value, setValue] = useState<T>();
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (!wanted || value !== undefined) return;
    let current = true;
    setFailed(false);
    load().then((found) => current && setValue(() => found.default), () => current && setFailed(true));
    return () => void (current = false);
  }, [load, wanted, value]);
  return { value, failed };
}

export function Drill({ task, design, hints: hintCount, progress, act, loadHints, loadAnswer, onReset }: {
  task: string;
  design: Design;
  hints: number;
  progress: DrillProgress;
  /** Applies a rule to the saved progress, and returns what the rule says. */
  act: <T>(rule: (progress: DrillProgress) => T) => T;
  loadHints: Loader<string[]>;
  loadAnswer: Loader<Answer>;
  onReset: () => void;
}) {
  const made = rules.chosen(design, progress);
  const [result, setResult] = useState<{ made: string; judged: Judged }>();
  const [missing, setMissing] = useState<string[]>([]);
  const [asking, setAsking] = useState<"example" | "reset">();
  const [example, setExample] = useState(false);
  const hints = useAsked(loadHints, progress.hintsUsed > 0);
  const answer = useAsked(loadAnswer, example);
  const resultHead = useRef<HTMLHeadingElement>(null);
  const exampleHead = useRef<HTMLHeadingElement>(null);
  // A result is of the design it was worked out for, and of no other.
  const shown = result && result.made === made.join() ? result.judged : undefined;

  useEffect(() => void (result && resultHead.current?.focus()), [result]);
  useEffect(() => void (example && answer.value && exampleHead.current?.focus()), [example, answer.value]);

  const check = () => {
    const without = rules.unexplained(design, progress);
    setMissing(without);
    if (without.length > 0) {
      document.getElementById(`because-${without[0]}`)?.focus();
      return;
    }
    const judged = rules.judge(design, made);
    if (judged.passed) act(rules.recordPass);
    setResult({ made: made.join(), judged });
  };
  const showExample = () => {
    act(rules.showSolution);
    setAsking(undefined);
    setExample(true);
  };
  const text = (id: string) => design.changes.find((c) => c.id === id)!.text;
  // Of those asked for at the last check, the ones still without a sentence.
  const unsaid = rules.unexplained(design, progress);
  const toWrite = missing.filter((id) => unsaid.includes(id));

  return (
    <div className="wrap drill-body">
      <div className="drill-brief">
        <div>
          {/* The task is Markdown from this repository, not user input. */}
          <div className="drill-task" dangerouslySetInnerHTML={{ __html: marked.parse(task, { async: false }) }} />
          <h2>Requirements</h2>
          <ul className="drill-list">{design.requirements.map((one) => <li key={one}>{one}</li>)}</ul>
        </div>
        <div>
          <h2>A check works out these</h2>
          <ul className="drill-list">{design.scenarios.map((one) => <li key={one.id}>{one.title}</li>)}</ul>
        </div>
      </div>

      <DesignView design={design} made={made} />

      <div className="drill-work">
        <Changes
          design={design}
          progress={progress}
          onToggle={(id, on) => {
            setMissing([]);
            act((p) => (on ? void rules.choose(design, p, id) : rules.undo(design, p, id)));
          }}
          onExplain={(id, because) => act((p) => rules.explain(p, id, because))}
        />

        <div className="buttons">
          <Button onClick={check}>Check the design</Button>
          {progress.outcome && <p className="drill-outcome">Result: <strong>{progress.outcome}</strong></p>}
        </div>
        {toWrite.length > 0 && <p className="drill-said" role="alert">Say what each change gives up before a check. Still to write: {toWrite.map(text).join("; ")}</p>}
        {result && !shown && <p className="muted" role="status">The design has changed since the check. Check it again.</p>}
        {shown && <Results judged={shown} head={resultHead} />}

        <section className="drill-help" aria-label="Help">
          {progress.hintsUsed > 0 && (hints.value
            ? <ol>{hints.value.slice(0, progress.hintsUsed).map((hint) => <li key={hint}>{hint}</li>)}</ol>
            : <p role="status">{hints.failed ? "The hints could not be loaded. Reload the page and try again." : "Loading the hint."}</p>)}
          <div className="buttons">
            {progress.hintsUsed < hintCount && <Button tone="secondary" onClick={() => act((p) => rules.hint(p, hintCount))}>Show a hint ({progress.hintsUsed + 1} of {hintCount})</Button>}
            {!example && <Button tone="secondary" onClick={() => (progress.outcome || progress.sawSolution ? showExample() : setAsking("example"))}>Show one design that passes</Button>}
            <Button tone="secondary" onClick={() => setAsking("reset")}>Start again</Button>
          </div>
          {asking === "example" && (
            <div className="confirm">
              <p>You have not passed yet. Seeing an example now is recorded, and a later pass says so.</p>
              <Button onClick={showExample}>Show it</Button>
              <Button tone="secondary" onClick={() => setAsking(undefined)}>Keep trying</Button>
            </div>
          )}
          {asking === "reset" && (
            <div className="confirm">
              <p>This removes your changes, your sentences, the hints shown and the result of this drill.</p>
              <Button onClick={() => { onReset(); setAsking(undefined); setExample(false); setResult(undefined); setMissing([]); }}>Remove them</Button>
              <Button tone="secondary" onClick={() => setAsking(undefined)}>Keep them</Button>
            </div>
          )}
        </section>

        {example && (answer.value
          ? <Example design={design} progress={progress} answer={answer.value} head={exampleHead} />
          : <p role="status">{answer.failed ? "The example could not be loaded. Reload the page and try again." : "Loading the example."}</p>)}
      </div>

      <ModelRules />
    </div>
  );
}

function Results({ judged, head }: { judged: Judged; head: React.Ref<HTMLHeadingElement> }) {
  const good = judged.scenarios.filter((s) => s.works && !s.lost && !s.twice).length;
  return (
    <section className="results" aria-labelledby="results-name">
      <h2 id="results-name" ref={head} tabIndex={-1}>
        {judged.passed ? "All scenarios pass, within the budget" : `${good} of ${judged.scenarios.length} scenarios pass`}
      </h2>
      {judged.spent > judged.budget && <p>The design costs {judged.spent} of {judged.budget} points. That is over the budget, so it does not pass.</p>}
      {judged.scenarios.map((s) => {
        const ok = s.works && !s.lost && !s.twice;
        return (
          <details key={s.id} className={ok ? "scenario" : "scenario is-failed"} open={!ok}>
            <summary><strong>{ok ? "Passes" : "Fails"}</strong> {s.title}</summary>
            <ol>{s.steps.map((step) => <li key={`${step.rule} ${step.text}`}>{step.text}{step.rule > 0 && <span className="scenario-rule"> Rule {step.rule}</span>}</li>)}</ol>
          </details>
        );
      })}
    </section>
  );
}

/** The learner's changes, with their sentences, beside the example's. */
function Example({ design, progress, answer, head }: { design: Design; progress: DrillProgress; answer: Answer; head: React.Ref<HTMLHeadingElement> }) {
  const made = rules.chosen(design, progress);
  const said = (id: string) => progress.choices.find((c) => c.id === id)?.because.trim();
  const cost = design.changes.reduce((total, c) => total + (answer.reference.includes(c.id) ? c.cost : 0), 0);
  const own = design.changes.filter((c) => made.includes(c.id) && !answer.reference.includes(c.id));
  return (
    <section className="example" aria-labelledby="example-name">
      <h2 id="example-name" ref={head} tabIndex={-1}>One design that passes, at {cost} of {design.budget} points</h2>
      <p>{answer.why}</p>
      <ul className="ruled">
        {design.changes.filter((c) => answer.reference.includes(c.id)).map((c) => (
          <li key={c.id}>
            <p>{c.text} <strong>{made.includes(c.id) ? "Also yours" : "Not in yours"}</strong></p>
            {said(c.id) && <p className="muted">You said it gives up: {said(c.id)}</p>}
          </li>
        ))}
      </ul>
      {own.length > 0 && (
        <>
          <h3>Only in your design</h3>
          <ul className="ruled">
            {own.map((c) => (
              <li key={c.id}>
                <p>{c.text}</p>
                {said(c.id) && <p className="muted">You said it gives up: {said(c.id)}</p>}
              </li>
            ))}
          </ul>
        </>
      )}
      <p className="muted">Another design can pass as well. Matching this one is not asked for.</p>
    </section>
  );
}
