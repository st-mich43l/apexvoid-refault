import { marked } from "marked";
import { useState } from "react";
import type { Case } from "../../case/content";
import { allSettled, investigated, type Progress, type Stage } from "../../case/rules";
import { INSTALL } from "../../install";
import type { Lab } from "../../labs";
import { Button } from "../../ui/Button";
import { CommandBlock } from "../../ui/CommandBlock";
import { Panel } from "../../ui/Panel";
import { Table } from "../../ui/Table";
import { sureName } from "./Predict";
import type { Edit } from "./Questions";
import { ticks } from "./ticks";
import { FAILED, useLoaded } from "./useLoaded";

const SIGN: Record<string, string> = { "+": "+ ", "-": "- ", " ": "  " };

/** The post-mortem and the reference fix, once every question is answered or shown. */
export function Reference({ data, progress, edit }: { data: Case; progress: Progress; edit: Edit }) {
  const [solution, failed] = useLoaded(progress.solutionShown ? data.solution : undefined);

  if (!progress.solutionShown) {
    return allSettled(progress, data.questions) && progress.prediction
      ? <p><Button onClick={() => edit((draft) => void (draft.solutionShown = true))}>Read the post-mortem and the fix</Button></p>
      : <p className="muted">These open when you have saved a prediction and every question above is answered or shown.</p>;
  }
  return (
    <>
      {failed && <p role="alert">{FAILED}</p>}
      {solution && (
        <>
          {/* The post-mortem is Markdown from this repository, not user input. Its headings sit under ours. */}
          <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(solution.postmortem.replace(/^##/gm, "###"), { async: false }) }} />
          <h3 className="fix-title">The reference fix</h3>
          <p className="muted">Each file as the broken lab ships it, changed to the reference. Lines that start with - go, and lines that start with + are new.</p>
          {solution.files.map(({ file, why, diff }) => (
            <div key={file} className="change">
              <h4>{file}</h4>
              <p>{ticks(why)}</p>
              <div className="record-output" role="group" aria-label={`Changes to ${file}`} tabIndex={0}>
                <pre>
                  {diff.map(([kind, line], i) => {
                    const Line = kind === "+" ? "ins" : kind === "-" ? "del" : "span";
                    return <Line key={i}>{SIGN[kind]}{line}{"\n"}</Line>;
                  })}
                </pre>
              </div>
            </div>
          ))}
        </>
      )}
    </>
  );
}

/** How the questions of one stage went, without a score. */
function stageResult(data: Case, progress: Progress, stage: Stage): string {
  const answers = data.questions.filter((q) => q.stage === stage).map((q) => progress.answers[q.id]);
  const shown = answers.filter((a) => !a?.solved).length;
  if (stage === "evidence") return `${answers.length - shown} of ${answers.length} found${shown ? `, ${shown} shown` : ""}`;
  if (shown) return "Shown, not found";
  return answers.every((a) => a.attempts === 1) ? "Found at the first choice" : "Found after another choice";
}

export function Investigated({ lab, data, progress, onRestart }: { lab: Lab; data: Case; progress: Progress; onRestart: () => void }) {
  const [asking, setAsking] = useState(false);
  if (!investigated(progress, data.questions)) return null;
  return (
    <section className="wrap case-end" aria-labelledby="done-title">
      <Panel tone="graphite">
        <h2 id="done-title">Investigated</h2>
        <p>You have investigated this case. You have not fixed it: this page cannot run your change. The lab counts as fixed when <code>refault check</code> passes on your computer.</p>
        <Table
          caption="How this investigation went"
          rows={[
            ["Evidence", `${progress.opened.length} of ${data.items.length} items looked at`],
            ["Questions on the evidence", stageResult(data, progress, "evidence")],
            ["The cause", stageResult(data, progress, "cause")],
            ["How sure you said you were", sureName(progress.confidence)],
            ["Prevention", stageResult(data, progress, "prevention")],
            ["Hints", progress.hintsUsed === 0 ? "None" : `${progress.hintsUsed} of ${data.hintCount}`],
          ]}
        />
        <h3>Next: fix it for real</h3>
        <p>Install the runner once, start the lab, change the files in your own editor, then run the checks.</p>
        <CommandBlock lines={[INSTALL, `refault start ${lab.id}`, "refault check"]} />
      </Panel>
      {asking ? (
        <div className="confirm">
          <p>This removes your prediction and answers for this case. It cannot be undone.</p>
          <Button onClick={() => { setAsking(false); onRestart(); }}>Remove and start again</Button>
          <Button tone="secondary" onClick={() => setAsking(false)}>Keep them</Button>
        </div>
      ) : (
        <p><Button tone="secondary" onClick={() => setAsking(true)}>Investigate again from the start</Button></p>
      )}
    </section>
  );
}
