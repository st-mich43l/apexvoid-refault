import { marked } from "marked";
import { useEffect, useState } from "react";
import { fix } from "virtual:case";
import type { Fix } from "../../case/content";
import { diff } from "../../case/diff";
import type { Key, Outcome, Progress } from "../../case/rules";
import type { Lab } from "../../labs";
import { Button } from "../../ui/Button";
import { CommandBlock } from "../../ui/CommandBlock";
import { Panel } from "../../ui/Panel";
import { TextLink } from "../../ui/TextLink";
import { useLoaded } from "./CasePage";
import { SURE } from "./Questions";
import { Text } from "../../case/Text";

const HEADLINE: Record<Outcome, string> = {
  investigated: "Investigated",
  "investigated with hints": "Investigated, with hints",
  "investigated after seeing an answer": "Investigated, after seeing an answer",
};

/** Shown once every question is found: the prediction beside the cause, the repair and the real outage. */
export function Review({ lab, progress, outcome, cause, onAgain }: { lab: Lab; progress: Progress; outcome: Outcome; cause: Key; onAgain: () => void }) {
  const { value, failed } = useLoaded<Fix>(fix[lab.id], true);
  const [asking, setAsking] = useState(false);
  const attempts = progress.answers[cause.id].attempts;
  const revealed = progress.answers[cause.id].revealed;

  return (
    <div className="case-wrap"><div className="review">
      <div role="status"><h2>{HEADLINE[outcome]}</h2></div>
      <dl>
        <dt>You predicted, {progress.sure === "guess" || !progress.sure ? "as a guess" : SURE[progress.sure].toLowerCase()}</dt>
        <dd>{progress.prediction}</dd>
        <dt>The cause</dt>
        <dd>{cause.options!.find((one) => one.correct)!.text}</dd>
        <dt>Found</dt>
        <dd>{revealed ? "It was shown to you" : attempts === 1 ? "On the first try" : `On try ${attempts}`}{progress.hintsUsed > 0 && `, with ${progress.hintsUsed} ${progress.hintsUsed === 1 ? "hint" : "hints"}`}</dd>
      </dl>
      <p>Compare your prediction with the cause yourself. What did you miss, and where was it?</p>

      {failed && <p role="alert">The repair could not be loaded. Reload the page and try again.</p>}
      {value && (
        <>
          <h3>One way to repair it</h3>
          <p className="muted">Other repairs can be just as good.</p>
          {value.changes.map((change) => <Change key={change.file} {...change} />)}
          <details>
            <summary>Read the post-mortem</summary>
            {/* Markdown from this repository, not user input. */}
            <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(value.postmortem, { async: false }) }} />
          </details>
        </>
      )}

      <Panel tone="graphite" className="for-real">
        <h3>Now fix it for real</h3>
        <p>You found the cause. Nothing is repaired yet. Run the lab on your own computer and fix it in your browser: choose “{lab.title}”, and its checks replay the failure against your fix.</p>
        <CommandBlock lines={["refault ui"]} />
        <TextLink href="/install">Set up your computer</TextLink>
        <p>Or with commands:</p>
        <CommandBlock lines={[`refault start ${lab.id}`]} />
      </Panel>
      {asking ? (
        <div className="confirm">
          <p>This clears your answers and prediction for this case. Your notes stay.</p>
          <Button onClick={onAgain}>Start again</Button>
          <Button tone="secondary" onClick={() => setAsking(false)}>Keep them</Button>
        </div>
      ) : (
        <div className="buttons">
          <Button href="/#labs">Choose another case</Button>
          <Button tone="secondary" onClick={() => setAsking(true)}>Investigate it again</Button>
        </div>
      )}
    </div></div>
  );
}

const SIGN = { same: " ", removed: "-", added: "+" };
const WORD = { same: "", removed: "Removed: ", added: "Added: " };

function Change({ file, why, before, after }: Fix["changes"][number]) {
  const [open, setOpen] = useState(false);
  const [lines, setLines] = useState<ReturnType<typeof diff>>();
  useEffect(() => {
    if (open && !lines) setLines(diff(before, after));
  }, [open]);
  return (
    <div className="change">
      <h4><code>{file}</code></h4>
      <p><Text>{why}</Text></p>
      <details onToggle={(event) => setOpen(event.currentTarget.open)}>
        <summary>Show the change</summary>
        <div className="diff" tabIndex={0} role="region" aria-label={`Change to ${file}`}>
          <pre>{lines?.map((line, i) => <span key={i} className={`line ${line.kind}`}><span className="visually-hidden">{WORD[line.kind]}</span><span aria-hidden="true">{SIGN[line.kind]} </span>{line.text}{"\n"}</span>)}</pre>
        </div>
      </details>
    </div>
  );
}
