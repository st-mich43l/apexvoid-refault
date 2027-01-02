// An architecture drill, with the screen of the website. Here the server keeps the
// progress and marks it, as `refault drill` does, so that both see one design.
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Drill, type Answer, type Checked, type Does } from "../../src/drill/Drill";
import * as rules from "../../src/drill/rules.ts";
import type { DrillProgress } from "../../src/drill/rules.ts";
import { post, why, type DrillView, type Job } from "./api";
import { Bar } from "./bits";

const progressOf = (drill: DrillView): DrillProgress => ({
  choices: drill.choices.map((choice) => ({ ...choice })),
  hintsUsed: drill.hints.length,
  sawSolution: drill.solutionShown,
  outcome: (drill.outcome || undefined) as DrillProgress["outcome"],
});

export function DesignRoom({ drill, job, load, lost }: { drill: DrillView; job: Job | null; load: () => Promise<DrillView | undefined>; lost: string }) {
  const design = drill.design!;
  const [progress, setProgress] = useState(() => progressOf(drill));
  const [error, setError] = useState("");
  const queue = useRef<Promise<unknown>>(Promise.resolve()); // Changes arrive in the order made.
  const pending = useRef(0);
  const typing = useRef(new Map<string, { timer: number; because: string }>()); // Sentences not sent yet.

  const again = async () => {
    const found = await load();
    if (found) setProgress(progressOf(found));
  };
  const send = (action: string, body: object = {}) => {
    pending.current++;
    queue.current = queue.current
      .then(() => post(`/api/drill/${action}`, { id: drill.id, ...body }))
      .then(() => setError(""), (caught) => (setError(why(caught)), again()))
      .finally(() => pending.current--);
    return queue.current;
  };
  const explain = (change: string) => {
    const typed = typing.current.get(change);
    if (!typed) return;
    clearTimeout(typed.timer);
    typing.current.delete(change);
    void send("explain", { change, because: typed.because });
  };
  /** Sends what is still being typed, and waits for everything to arrive. */
  const flush = () => {
    for (const change of [...typing.current.keys()]) explain(change);
    return queue.current;
  };
  useEffect(() => () => void flush(), []);

  // What a terminal or another tab changed is shown, unless something is on its way.
  useEffect(() => {
    if (pending.current === 0 && typing.current.size === 0) setProgress(progressOf(drill));
  }, [drill]);

  const edit = (rule: (copy: DrillProgress) => void) =>
    setProgress((before) => {
      const copy = { ...before, choices: before.choices.map((choice) => ({ ...choice })) };
      rule(copy);
      return copy;
    });

  const does: Does = {
    toggle: (id, on) => {
      edit((copy) => (on ? void rules.choose(design, copy, id) : rules.undo(design, copy, id)));
      void flush().then(() => send(on ? "change" : "undo", { change: id }));
    },
    explain: (id, because) => {
      edit((copy) => rules.explain(copy, id, because));
      clearTimeout(typing.current.get(id)?.timer);
      typing.current.set(id, { because, timer: window.setTimeout(() => explain(id), 400) });
    },
    check: async () => {
      await flush();
      try {
        const judged = await post<Checked>("/api/drill/check", { id: drill.id });
        setError("");
        await again();
        return judged;
      } catch (caught) {
        setError(why(caught));
        await again();
      }
    },
    hint: () => void flush().then(() => send("hint")).then(again),
    sawExample: () => edit(rules.showSolution), // The server records it as it sends the example.
    reset: () => void flush().then(() => send("reset", { confirm: true })).then(again),
  };

  const loadHints = useMemo(() => () => Promise.resolve({ default: drill.hints }), [drill.hints.join("\n")]);
  const loadAnswer = useCallback(() => post<Answer>("/api/drill/solution", { id: drill.id, confirm: true }).then((found) => ({ default: found })), [drill.id]);

  return (
    <>
      <Bar at="drills" />
      <main id="main" tabIndex={-1}>
        <header className="wrap lab-head">
          <p><a className="text-link" href="#drills">All drills</a></p>
          <h1>{drill.title}</h1>
          <p className="lead">{drill.summary}</p>
          <p className="muted">Architecture, {drill.level}, about {drill.minutes} minutes</p>
          {(error || lost) && <p className="problem" role="alert">{error || lost}</p>}
          {job?.running && <p role="status">Something else is running. The design can still be changed and checked.</p>}
        </header>
        <Drill task={drill.task} design={design} hints={drill.hintsTotal} progress={progress} does={does} loadHints={loadHints} loadAnswer={loadAnswer} />
      </main>
    </>
  );
}
