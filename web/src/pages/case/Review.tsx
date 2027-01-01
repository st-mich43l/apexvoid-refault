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
import { Found } from "../../case/asked";
import { Text } from "../../case/Text";
import { PracticeData } from "../PracticeData";
import { useLoaded } from "./CasePage";
import { Notes, SURE, type Act } from "./Questions";

const HEADLINE: Record<Outcome, string> = {
  investigated: "Investigated",
  "investigated with hints": "Investigated, with hints",
  "investigated after seeing an answer": "Investigated, after seeing an answer",
};

/** Its own view, once every question is found: the prediction beside the cause, the repair and the real outage. */
export function Review({ lab, progress, outcome, cause, prevention, act, onAgain }: {
  lab: Lab;
  progress: Progress;
  outcome: Outcome;
  cause: Key & { prompt: string };
  prevention: Key & { prompt: string };
  act: Act;
  onAgain: () => void;
}) {
  const { value, failed } = useLoaded<Fix>(fix[lab.id], true);
  const [asking, setAsking] = useState(false);
  const attempts = progress.answers[cause.id].attempts;
  const revealed = progress.answers[cause.id].revealed;
  const right = (question: Key) => question.options!.find((one) => one.correct)!.text;

  return (
    <div className="review-view">
      <div role="status"><h2>{HEADLINE[outcome]}</h2></div>
      <div className="review-pair">
        <div>
          <h3>You predicted, {progress.sure === "guess" || !progress.sure ? "as a guess" : SURE[progress.sure].toLowerCase()}</h3>
          <p>{progress.prediction}</p>
        </div>
        <div>
          <h3>The cause</h3>
          <p><Text>{right(cause)}</Text></p>
          <details>
            <summary>Why this is the cause</summary>
            <p><Text>{cause.explanation ?? ""}</Text></p>
          </details>
        </div>
      </div>
      <p className="muted">
        {revealed ? "It was shown to you" : attempts === 1 ? "On the first try" : `On try ${attempts}`}{progress.hintsUsed > 0 && `, with ${progress.hintsUsed} ${progress.hintsUsed === 1 ? "hint" : "hints"}`}. Compare your prediction with the cause yourself. What did you miss, and where was it?
      </p>
      <Found long prompt={prevention.prompt} answer={right(prevention)} revealed={progress.answers[prevention.id].revealed} explanation={prevention.explanation ?? ""} />

      {failed && <p role="alert">The repair could not be loaded. Reload the page and try again.</p>}
      {value && (
        <>
          <h3>One way to repair it</h3>
          <p className="muted">Other repairs can be just as good.</p>
          {value.changes.map((change) => <Change key={change.file} {...change} />)}
          <details className="post-mortem">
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
      <Notes progress={progress} act={act} />
      <PracticeData />
      <p className="review-foot">Labs are inspired by public post-mortems and are not endorsed by the companies involved.</p>
    </div>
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
