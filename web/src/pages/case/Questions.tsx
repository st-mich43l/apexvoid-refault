import { useEffect, useRef, useState, type ReactNode } from "react";
import { choices, marks } from "virtual:case";
import type { Choices as ChoiceContent, Evidence } from "../../case/content";
import * as rules from "../../case/rules";
import type { Key, Progress, Sure } from "../../case/rules";
import type { Lab } from "../../labs";
import { Button } from "../../ui/Button";
import { Choices } from "../../ui/Choices";
import { Field } from "../../ui/Field";
import { useLoaded } from "./CasePage";
import { Review } from "./Review";
import { Text } from "./Text";

type Act = <T>(rule: (progress: Progress) => T) => T;

export const SURE: Record<Sure, string> = { guess: "A guess", fairly: "Fairly sure", certain: "Certain" };

/** What the learner makes of the evidence, step by step, beside the evidence itself. */
export function Questions({ lab, evidence, progress, act, children }: { lab: Lab; evidence: Evidence; progress: Progress; act: Act; children: ReactNode }) {
  const unlocked = rules.unlocked(progress);
  const { value: more, failed } = useLoaded<ChoiceContent>(choices[lab.id], unlocked);
  const [cause, prevention] = ["cause", "prevention"].map((stage) => more?.questions.find((q) => q.stage === stage));
  const found = evidence.questions.filter((q) => rules.settled(progress, q.id)).length;
  const ids = [...evidence.questions.map((q) => q.id), ...(cause ? [cause.id] : []), ...(prevention ? [prevention.id] : [])];
  const outcome = more ? rules.outcome(progress, ids) : undefined;
  useEffect(() => {
    if (outcome && progress.done === undefined) act((one) => (one.done = Date.now()));
  }, [outcome]);
  const causeDone = cause !== undefined && rules.settled(progress, cause.id);

  return (
    <>
      <div className="case-wrap case-body">
        {children}
        <section className="ask" aria-label="Questions">
          <Step number={1} title="What does the evidence show?" done={found === evidence.questions.length} state={`${found} of ${evidence.questions.length}`}>
            {evidence.questions.map((question) => <Value key={question.id} lab={lab.id} question={question} progress={progress} act={act} />)}
          </Step>

          <Step number={2} title="What do you think is wrong?" done={unlocked} state={unlocked ? "saved" : ""}>
            <Predict progress={progress} act={act} />
          </Step>

          <Step number={3} title="What is the cause?" done={causeDone} state={unlocked ? "" : "after your prediction"} closed={!unlocked}>
            {failed && <p role="alert">The options could not be loaded. Reload the page and try again.</p>}
            {cause && <Choice question={cause} progress={progress} act={act} />}
            {more && !causeDone && <Hints hints={more.hints} progress={progress} act={act} />}
          </Step>

          <Step number={4} title="How would you catch it earlier?" done={prevention !== undefined && rules.settled(progress, prevention.id)} state={causeDone ? "" : "after the cause"} closed={!causeDone}>
            {prevention && <Choice question={prevention} progress={progress} act={act} />}
          </Step>

          {!outcome && causeDone && found < evidence.questions.length && <p className="muted step">Answer the evidence questions in step 1 to finish the case.</p>}
        </section>
      </div>
      {outcome && <Review lab={lab} progress={progress} outcome={outcome} cause={cause!} onAgain={() => act((one) => Object.assign(one, { ...rules.begin(), sure: undefined, notes: one.notes, done: one.done }))} />}
    </>
  );
}

function Step({ number, title, done, state, closed = false, children }: { number: number; title: string; done: boolean; state: string; closed?: boolean; children: ReactNode }) {
  return (
    <div className={closed ? "step closed" : "step"}>
      <div className="step-head">
        <span className="step-number" aria-hidden="true">{number}</span>
        <h2>{title}</h2>
        <span className="muted">{done ? (state && state !== "saved" ? `${state}, done` : state || "done") : state}</span>
      </div>
      {!closed && <div className="step-body">{children}</div>}
    </div>
  );
}

/** Says what happened to the last answer. It is always there, so that a screen reader hears a change. */
const Said = ({ children }: { children?: ReactNode }) => <div className="said" role="status">{children}</div>;

function Value({ lab, question, progress, act }: { lab: string; question: { id: string; prompt: string }; progress: Progress; act: Act }) {
  const record = progress.answers[question.id];
  const settled = rules.settled(progress, question.id);
  const [text, setText] = useState("");
  const [said, setSaid] = useState("");
  const [asked, setAsked] = useState(false); // The marks load with the first answer.
  const { value: keys, failed } = useLoaded<Key[]>(marks[lab], asked || settled);
  const key = keys?.find((one) => one.id === question.id);
  const waiting = useRef(false);

  const mark = () => {
    if (!key) return void ([waiting.current] = [true], setAsked(true));
    waiting.current = false;
    const result = act((one) => rules.answer(one, key, text));
    if (result && !result.correct) setSaid(`“${text.trim()}” is not it. Look at the evidence again.`);
  };
  useEffect(() => {
    if (key && waiting.current) mark();
  }, [key]);

  if (settled) {
    return (
      <div className="answered">
        <h3>{question.prompt}</h3>
        <Said>
          {key && (
            <p><strong>{record.revealed ? "Shown" : "Right"}: {key.accept![0]}.</strong> <Text>{key.explanation}</Text></p>
          )}
        </Said>
      </div>
    );
  }
  return (
    <form className="value" onSubmit={(event) => { event.preventDefault(); if (text.trim()) mark(); }}>
      <Field label={question.prompt}>{(props) => <input {...props} type="text" value={text} autoComplete="off" spellCheck={false} onChange={(event) => setText(event.target.value)} />}</Field>
      <Said>{failed ? <p>The answer could not be checked. Reload the page and try again.</p> : said && <p>{said}</p>}</Said>
      <div className="buttons">
        <button type="submit" className="button" disabled={text.trim() === ""}>Answer</button>
        {record && key && <Button tone="secondary" onClick={() => act((one) => rules.reveal(one, key))}>Show the answer</Button>}
      </div>
    </form>
  );
}

function Predict({ progress, act }: { progress: Progress; act: Act }) {
  const [text, setText] = useState("");
  const [sure, setSure] = useState<Sure>("guess");
  const notes = (
    <Field label="Your notes" note="Saved as you type.">
      {(props) => <textarea {...props} rows={3} value={progress.notes} onChange={(event) => act((one) => (one.notes = event.target.value))} />}
    </Field>
  );
  if (rules.unlocked(progress)) {
    return (
      <>
        <blockquote>{progress.prediction}</blockquote>
        <p className="muted">You were {SURE[progress.sure ?? "guess"].toLowerCase() === "a guess" ? "guessing" : SURE[progress.sure!].toLowerCase()}.</p>
        {notes}
      </>
    );
  }
  return (
    <>
      {notes}
      <Field label="In your own words, why is this happening?" note="Write it before you see any options. It cannot be changed afterwards.">
        {(props) => <textarea {...props} rows={3} value={text} onChange={(event) => setText(event.target.value)} />}
      </Field>
      <fieldset className="sure">
        <legend>How sure are you?</legend>
        {(Object.keys(SURE) as Sure[]).map((one) => (
          <label key={one}><input type="radio" name="sure" value={one} checked={sure === one} onChange={() => setSure(one)} /> {SURE[one]}</label>
        ))}
      </fieldset>
      <Button disabled={text.trim() === ""} onClick={() => act((one) => rules.predict(one, text) && (one.sure = sure))}>Save my prediction</Button>
    </>
  );
}

function Choice({ question, progress, act }: { question: Key & { prompt: string }; progress: Progress; act: Act }) {
  const [value, setValue] = useState("");
  const [feedback, setFeedback] = useState("");
  const record = progress.answers[question.id];
  if (rules.settled(progress, question.id)) {
    return (
      <div className="answered">
        <h3>{question.prompt}</h3>
        <Said>
          <p><strong>{record.revealed ? "Shown" : "Right"}: {question.options!.find((one) => one.correct)!.text}</strong></p>
          <p><Text>{question.explanation}</Text></p>
        </Said>
      </div>
    );
  }
  return (
    <div className="choice-question">
      <Choices legend={question.prompt} name={question.id} value={value} onChange={(next) => { setValue(next); setFeedback(""); }} options={question.options!.map((one) => ({ value: one.id, label: one.text }))} />
      <Said>{feedback && <p><strong>Not that.</strong> <Text>{feedback}</Text></p>}</Said>
      <div className="buttons">
        <Button disabled={value === ""} onClick={() => setFeedback(act((one) => rules.answer(one, question, value))?.feedback ?? "")}>Answer</Button>
        {record && <Button tone="secondary" onClick={() => act((one) => rules.reveal(one, question))}>Show the answer</Button>}
      </div>
    </div>
  );
}

function Hints({ hints, progress, act }: { hints: string[]; progress: Progress; act: Act }) {
  const used = progress.hintsUsed;
  // The later hints are about the repair, which happens on the learner's computer.
  return (
    <div className="hints">
      <div role="status">{used > 0 && <ol>{hints.slice(0, used).map((hint) => <li key={hint}><Text>{hint}</Text></li>)}</ol>}</div>
      {used > 0 && <p className="muted">Hints are written for the running lab. Look for the same command in the evidence.</p>}
      {used < hints.length
        ? <Button tone="secondary" onClick={() => act((one) => rules.hint(one, hints.length))}>{used === 0 ? "Give me a hint" : `Another hint (${used} of ${hints.length} used)`}</Button>
        : <p className="muted">There are no more hints.</p>}
    </div>
  );
}
