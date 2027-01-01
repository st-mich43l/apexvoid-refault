import { useEffect, useRef, useState } from "react";
import { marks } from "virtual:case";
import { Asking, Found, Later } from "../../case/asked";
import type { Choices as ChoiceContent, Evidence } from "../../case/content";
import { ChoiceForm, Hints } from "../../case/parts";
import * as rules from "../../case/rules";
import type { Key, Progress, Sure } from "../../case/rules";
import { Text } from "../../case/Text";
import type { Lab } from "../../labs";
import { store } from "../../practiceData";
import { Button } from "../../ui/Button";
import { Field } from "../../ui/Field";
import { PracticeData } from "../PracticeData";
import { useLoaded } from "./CasePage";
import type { View } from "./Investigation";

export type Act = <T>(rule: (progress: Progress) => T) => T;

export const SURE: Record<Sure, string> = { guess: "A guess", fairly: "Fairly sure", certain: "Certain" };

const TITLES = ["What does the evidence show?", "What do you think is wrong?", "What is the cause?", "How would you catch it earlier?"];
const ONWARD = ["Back to the evidence", "Next: your prediction", "Next: the cause", "Next: how to catch it earlier"];

type Asked = Key & { prompt: string };
type Props = { lab: Lab; evidence: Evidence; progress: Progress; act: Act; view: number; go: (view: View) => void; done: boolean[]; more?: ChoiceContent; failed: boolean };

/** The notes, which stay within reach in every step and in the review. */
export function Notes({ progress, act }: { progress: Progress; act: Act }) {
  return (
    <Field label="Your notes">
      {(props) => <textarea {...props} rows={3} placeholder="Saved as you type." value={progress.notes} onChange={(event) => act((one) => (one.notes = event.target.value))} />}
    </Field>
  );
}

/** What the learner makes of the evidence, one step at a time. */
export function Questions({ lab, evidence, progress, act, view, go, done, more, failed }: Props) {
  const [cause, prevention] = [lab.asks.cause, lab.asks.prevention].map((id) => more?.questions.find((one) => one.id === id));
  const found = evidence.questions.filter((one) => rules.settled(progress, one.id)).length;
  const onward = done.indexOf(false); // The first step still to do, if any.
  const top = useRef<HTMLDivElement>(null);
  const first = useRef(true);
  const unlocked = rules.unlocked(progress);

  // A new step starts at its top, and says its name.
  useEffect(() => {
    if (first.current) return void (first.current = false);
    top.current?.scrollTo(0, 0);
    top.current?.querySelector<HTMLElement>("h2")?.focus();
  }, [view]);

  const prediction = unlocked && (
    <div className="q done long">
      <p className="q-prompt">Your prediction</p>
      <p className="q-answer"><strong>{progress.prediction}</strong></p>
    </div>
  );

  return (
    <section className="case-ask" aria-label="Questions">
      <div className="case-ask-scroll" ref={top}>
        <h2 tabIndex={-1}>{TITLES[view - 1]}</h2>

        {view === 1 && (
          <>
            <p className="q-count">{found} of {evidence.questions.length} found</p>
            <EvidenceQuestions lab={lab.id} questions={evidence.questions} progress={progress} act={act} />
          </>
        )}

        {view === 2 && <Predict progress={progress} act={act} onSaved={() => go(3)} />}

        {view === 3 && (
          <>
            {prediction}
            {failed && <p role="alert">The options could not be loaded. Reload the page and try again.</p>}
            {cause && <Choice question={cause} progress={progress} act={act} />}
            {more && !done[2] && (
              // The later hints are about the repair, which happens on the learner's computer.
              <Hints hints={more.hints.slice(0, progress.hintsUsed)} total={more.hints.length} onMore={() => act((one) => rules.hint(one, more.hints.length))} note="Hints are written for the running lab. Look for the same command in the evidence." />
            )}
          </>
        )}

        {view === 4 && (
          <>
            {cause && <Choice question={cause} progress={progress} act={act} />}
            {prevention && <Choice question={prevention} progress={progress} act={act} />}
          </>
        )}

        {done[view - 1] && (
          <div className="case-onward">
            {done[2] && done[3] && onward === 0 && <p className="muted">Answer the evidence questions to finish the case.</p>}
            <Button onClick={() => go(onward < 0 ? "review" : onward + 1)}>{onward < 0 ? "See the review" : ONWARD[onward]}</Button>
          </div>
        )}
        {view === 1 && !done[0] && !unlocked && (
          <div className="case-onward"><Button tone="secondary" onClick={() => go(2)}>Predict before answering</Button></div>
        )}

        <details className="case-data" open={store.blocked() || store.aside().length > 0 || undefined}>
          <summary>Your data</summary>
          <PracticeData />
        </details>
        <a className="case-about-narrow text-link" href={`/labs/${lab.id}`}>About this lab</a>
      </div>
      <div className="case-notes">
        <Notes progress={progress} act={act} />
      </div>
    </section>
  );
}

function EvidenceQuestions({ lab, questions, progress, act }: { lab: string; questions: { id: string; prompt: string }[]; progress: Progress; act: Act }) {
  const open = questions.filter((one) => !rules.settled(progress, one.id));
  const [chosen, setChosen] = useState<string>();
  const current = open.find((one) => one.id === chosen) ?? open[0];
  const moved = useRef(false); // Focus follows the learner, not the page load.
  const [said, setSaid] = useState("");

  return (
    <>
      {questions.map((question) => (
        <Value
          key={question.id} lab={lab} question={question} progress={progress} act={act}
          current={question.id === current?.id} focus={moved.current}
          onChoose={() => { moved.current = true; setChosen(question.id); }}
          onSettled={(words) => { moved.current = true; setSaid(words); }}
        />
      ))}
      <p className="visually-hidden" role="status">{said}</p>
    </>
  );
}

function Value({ lab, question, progress, act, current, focus, onChoose, onSettled }: {
  lab: string;
  question: { id: string; prompt: string };
  progress: Progress;
  act: Act;
  current: boolean;
  focus: boolean;
  onChoose: () => void;
  onSettled: (said: string) => void;
}) {
  const record = progress.answers[question.id];
  const settled = rules.settled(progress, question.id);
  const [said, setSaid] = useState("");
  const [asked, setAsked] = useState(false); // The marks load with the first answer.
  const { value: keys, failed } = useLoaded<Key[]>(marks[lab], asked || settled);
  const key = keys?.find((one) => one.id === question.id);
  const waiting = useRef("");

  const mark = (text: string) => {
    if (!key) return void ([waiting.current] = [text], setAsked(true));
    waiting.current = "";
    const result = act((one) => rules.answer(one, key, text));
    if (!result) return;
    if (result.correct) onSettled("Right.");
    else setSaid(`“${text.trim()}” is not it. Look at the evidence again.`);
  };
  useEffect(() => {
    if (key && waiting.current) mark(waiting.current);
  }, [key]);

  if (settled) {
    return key
      ? <Found prompt={question.prompt} answer={key.accept![0]} revealed={record.revealed} explanation={key.explanation ?? ""} />
      : <div className="q done"><p className="q-prompt">{question.prompt}</p></div>;
  }
  if (!current) return <Later prompt={question.prompt} onChoose={onChoose} />;
  return (
    <Asking
      prompt={question.prompt}
      focus={focus}
      said={failed ? <p>The answer could not be checked. Reload the page and try again.</p> : said && <p>{said}</p>}
      onAnswer={mark}
      reveal={record && key && <Button tone="secondary" onClick={() => { act((one) => rules.reveal(one, key)); onSettled("Shown."); }}>Show the answer</Button>}
    />
  );
}

function Predict({ progress, act, onSaved }: { progress: Progress; act: Act; onSaved: () => void }) {
  const [text, setText] = useState("");
  const [sure, setSure] = useState<Sure>("guess");
  if (rules.unlocked(progress)) {
    const how = SURE[progress.sure ?? "guess"].toLowerCase();
    return (
      <>
        <blockquote>{progress.prediction}</blockquote>
        <p className="muted">You were {how === "a guess" ? "guessing" : how}.</p>
      </>
    );
  }
  return (
    <div className="predict">
      <Field label="In your own words, why is this happening?" note="Write it before you see any options. It cannot be changed afterwards.">
        {(props) => <textarea {...props} rows={4} value={text} onChange={(event) => setText(event.target.value)} />}
      </Field>
      <fieldset className="sure">
        <legend>How sure are you?</legend>
        {(Object.keys(SURE) as Sure[]).map((one) => (
          <label key={one}><input type="radio" name="sure" value={one} checked={sure === one} onChange={() => setSure(one)} /> {SURE[one]}</label>
        ))}
      </fieldset>
      <Button disabled={text.trim() === ""} onClick={() => act((one) => rules.predict(one, text) && ((one.sure = sure), true)) && onSaved()}>Save my prediction</Button>
    </div>
  );
}

function Choice({ question, progress, act }: { question: Asked; progress: Progress; act: Act }) {
  const [feedback, setFeedback] = useState("");
  const record = progress.answers[question.id];
  if (rules.settled(progress, question.id)) {
    return <Found long prompt={question.prompt} answer={question.options!.find((one) => one.correct)!.text} revealed={record.revealed} explanation={question.explanation ?? ""} />;
  }
  return (
    <ChoiceForm
      question={question}
      said={feedback && <p><strong>Not that.</strong> <Text>{feedback}</Text></p>}
      onChange={() => setFeedback("")}
      onAnswer={(value) => setFeedback(act((one) => rules.answer(one, question, value))?.feedback ?? "")}
      reveal={record && <Button tone="secondary" onClick={() => act((one) => rules.reveal(one, question))}>Show the answer</Button>}
    />
  );
}
