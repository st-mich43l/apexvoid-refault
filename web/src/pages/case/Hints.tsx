import { useState } from "react";
import type { Case } from "../../case/content";
import { nextHint, unlocked, type Progress } from "../../case/rules";
import { Button } from "../../ui/Button";
import type { Edit } from "./Questions";
import { ticks } from "./ticks";
import { FAILED, useLoaded } from "./useLoaded";

export function Hints({ data, progress, edit }: { data: Case; progress: Progress; edit: Edit }) {
  const [hints, failed] = useLoaded(progress.hintsUsed > 0 ? data.hints : undefined);
  const [problem, setProblem] = useState("");
  if (!unlocked(progress)) return null;

  const ask = () =>
    data.hints().then(
      () => edit((draft) => void nextHint(draft, data.hintCount)),
      () => setProblem(FAILED),
    );
  return (
    <div className="hints">
      <ol aria-live="polite">
        {hints?.slice(0, progress.hintsUsed).map((hint, i) => <li key={i}><strong>Hint {i + 1} of {data.hintCount}.</strong> {ticks(hint)}</li>)}
      </ol>
      {(failed || problem) && <p role="alert">{FAILED}</p>}
      {progress.hintsUsed < data.hintCount
        ? <p><Button tone="secondary" onClick={ask}>Ask for a hint</Button></p>
        : <p className="muted">There are no more hints.</p>}
      <p className="muted">Hints and feedback are the ones the command line gives. Where they name a command or a file, look for it in the evidence.</p>
    </div>
  );
}
