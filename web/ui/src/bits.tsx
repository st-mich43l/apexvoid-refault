import { useEffect, useRef } from "react";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import type { Job, Problem } from "./api";

export const ACTING = { start: "Starting", stop: "Stopping", reset: "Resetting", check: "Checking" };
const FAILED = { start: "The lab did not start", stop: "The lab did not stop", reset: "The lab was not reset", check: "The check did not run" };
const DRILL_FAILED = { ...FAILED, start: "The drill did not start" };

/** The header of the two lists. */
export function Bar({ at }: { at: "labs" | "drills" }) {
  return (
    <header className="wrap bar">
      <a className="wordmark" href="#labs">Refault</a>
      <nav aria-label="Practice">
        <a href="#labs" aria-current={at === "labs" ? "page" : undefined}>Labs</a>
        <a href="#drills" aria-current={at === "drills" ? "page" : undefined}>Drills</a>
      </nav>
    </header>
  );
}

export function ProblemNote({ problem }: { problem: Problem }) {
  return (
    <div className="problem" role="alert">
      <strong>{problem.title}</strong>
      <p><Text>{problem.next}</Text></p>
    </div>
  );
}

/** What a long action is printing, and how it ended. */
export function JobOutput({ job, title }: { job: Job; title: string }) {
  const out = useRef<HTMLPreElement>(null);
  useEffect(() => {
    if (out.current) out.current.scrollTop = out.current.scrollHeight;
  }, [job.output]);
  return (
    <div className="job">
      <p role="status"><strong>{job.running ? `${ACTING[job.kind]} ${title}…` : job.error ? `${(job.drill ? DRILL_FAILED : FAILED)[job.kind]}.` : "Finished."}</strong></p>
      {job.problem && <ProblemNote problem={job.problem} />}
      {job.error && !job.problem && <p role="alert">{job.error}</p>}
      {job.output && <pre ref={out} tabIndex={0} aria-label="Output" role="region">{job.output}</pre>}
    </div>
  );
}

/** A question the learner answers before something happens. The words are the server's. */
export function Confirm({ text, yes, onYes, onNo }: { text: string; yes: string; onYes: () => void; onNo: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    if (!dialog.current?.open) dialog.current?.showModal();
  }, []);
  return (
    <dialog ref={dialog} className="ask-first" aria-label="Please confirm" onCancel={(event) => { event.preventDefault(); onNo(); }}>
      <p>{text}</p>
      <div className="buttons">
        {/* Cancel comes first, so that Enter does nothing that cannot be undone. */}
        <Button tone="secondary" onClick={onNo}>Cancel</Button>
        <Button onClick={onYes}>{yes}</Button>
      </div>
    </dialog>
  );
}
