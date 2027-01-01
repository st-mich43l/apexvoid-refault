import { useEffect, useRef, useState, type ReactNode } from "react";
import { Asking, Found, Later, Queue, type Turn } from "../../src/case/asked";
import { ChoiceForm, Hints } from "../../src/case/parts";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import { Field } from "../../src/ui/Field";
import { post, why, type Lab, type Question } from "./api";

/** The six steps of a lab, in the order of `refault status`. */
export const NAMES = ["Evidence", "Prediction", "Cause", "Fix", "Prevention", "Compare"];
const TITLES = ["What does the system show?", "What do you think is wrong?", "What is the cause?", "Fix it", "How would you catch it earlier?", "Compare your fix"];
const ONWARD = ["Back to the evidence", "Next: your prediction", "Next: the cause", "Next: fix it", "Next: how to catch it earlier", "Next: compare"];

/** What the learner makes of the system, one step at a time. The server marks it. */
export function Steps({ lab, view, go, onChanged, onCompare }: { lab: Lab; view: number; go: (view: number) => void; onChanged: () => void; onCompare: () => void }) {
  const unlocked = lab.prediction !== "" || lab.passed;
  const next = lab.steps.findIndex((one) => !one.done);
  const questions = (stage: Question["stage"]) => lab.questions.filter((one) => one.stage === stage);
  const evidence = questions("evidence");
  const found = evidence.filter(settled).length;
  const top = useRef<HTMLDivElement>(null);
  const shown = useRef(0);

  // A step that the learner goes to starts at its top, and says its name.
  useEffect(() => {
    if (shown.current !== 0 && shown.current !== view) {
      top.current?.scrollTo(0, 0);
      top.current?.querySelector<HTMLElement>("h2")?.focus();
    }
    shown.current = view;
  }, [view]);

  const choices = (stage: Question["stage"]) => questions(stage).map((one) => <Choice key={one.id} question={one} onChanged={onChanged} />);

  return (
    <section className="case-ask" aria-label="Questions">
      <div className="case-ask-scroll" ref={top}>
        <h2 tabIndex={-1}>{TITLES[view - 1]}</h2>

        {view === 1 && (
          <>
            <p className="q-count">{found} of {evidence.length} found</p>
            <Queue items={evidence} settled={settled}>
              {(question, turn) => <Value key={question.id} question={question} onChanged={onChanged} {...turn} />}
            </Queue>
            <p className="muted">Look around before you change anything, in the logs, the files and a shell.</p>
          </>
        )}
        {view === 2 && <Predict saved={lab.prediction} onChanged={onChanged} onSaved={() => go(3)} />}
        {view === 3 && (
          <>
            {lab.prediction !== "" && (
              <div className="q done long">
                <p className="q-prompt">Your prediction</p>
                <p className="q-answer"><strong>{lab.prediction}</strong></p>
              </div>
            )}
            {unlocked ? choices("cause") : <p className="muted">This opens after your prediction.</p>}
            <LabHints lab={lab} onChanged={onChanged} />
          </>
        )}
        {view === 4 && (
          <>
            <p>Change the files, then choose <strong>Check my fix</strong>. The checks replay the failure against what you saved.</p>
            <LabHints lab={lab} onChanged={onChanged} />
          </>
        )}
        {view === 5 && (unlocked ? choices("prevention") : <p className="muted">This opens after your prediction.</p>)}
        {view === 6 && (
          <>
            <p className="muted">One way to repair it, beside your files, and what happened in the real outage.</p>
            <Button tone="secondary" onClick={onCompare}>Compare with the reference</Button>
          </>
        )}

        {lab.steps[view - 1].done && next >= 0 && (
          <div className="case-onward"><Button onClick={() => go(next + 1)}>{ONWARD[next]}</Button></div>
        )}
        {view === 1 && !lab.steps[0].done && !unlocked && (
          <div className="case-onward"><Button tone="secondary" onClick={() => go(2)}>Predict before answering</Button></div>
        )}
      </div>
    </section>
  );
}

const settled = (question: Question) => question.solved || question.revealed;

function LabHints({ lab, onChanged }: { lab: Lab; onChanged: () => void }) {
  const [failed, setFailed] = useState("");
  if (lab.prediction === "") return <p className="muted">Hints open after you save a prediction.</p>;
  const more = () => post("/api/hint").then(() => (setFailed(""), onChanged()), (caught) => setFailed(why(caught)));
  return (
    <>
      <Hints hints={lab.hints} total={lab.hintsTotal} onMore={() => void more()} note="Using a hint is recorded with your result." />
      {failed && <p role="alert">{failed}</p>}
    </>
  );
}

const found = (question: Question, long: boolean) => (
  <Found long={long} prompt={question.prompt} answer={question.answer ?? ""} revealed={question.revealed && !question.solved} explanation={question.explanation ?? ""} />
);

/** Sends an answer, or asks to see it. */
function useMarking(question: Question, onChanged: () => void) {
  const [said, setSaid] = useState<ReactNode>();
  const answer = async (value: string) => {
    setSaid(<p>Checking your answer.</p>);
    try {
      const mark = await post<{ correct: boolean; feedback: string }>("/api/answer", { id: question.id, value });
      setSaid(mark.correct ? undefined : <p><strong>Not that.</strong> <Text>{mark.feedback}</Text></p>);
      onChanged();
      return mark.correct;
    } catch (caught) {
      setSaid(<p>{why(caught)}</p>);
      return false;
    }
  };
  const show = () => post("/api/reveal", { id: question.id }).then(onChanged, (caught) => setSaid(<p>{why(caught)}</p>));
  const reveal = question.tried && <Button tone="secondary" onClick={() => void show()}>Show the answer</Button>;
  return { said, answer, reveal, forget: () => setSaid(undefined) };
}

function Value({ question, onChanged, current, focus, onChoose, onSettled }: Turn & { question: Question; onChanged: () => void }) {
  const marking = useMarking(question, onChanged);
  if (settled(question)) return found(question, false);
  if (!current) return <Later prompt={question.prompt} onChoose={onChoose} />;
  const answer = async (value: string) => {
    if (await marking.answer(value)) onSettled("Right.");
  };
  return <Asking prompt={question.prompt} focus={focus} said={marking.said} onAnswer={(value) => void answer(value)} reveal={marking.reveal} />;
}

function Choice({ question, onChanged }: { question: Question; onChanged: () => void }) {
  const marking = useMarking(question, onChanged);
  if (settled(question)) return found(question, true);
  if (question.type !== "choice") {
    return <Asking prompt={question.prompt} focus={false} said={marking.said} onAnswer={(value) => void marking.answer(value)} reveal={marking.reveal} />;
  }
  return <ChoiceForm question={question} said={marking.said} onChange={marking.forget} onAnswer={(value) => void marking.answer(value)} reveal={marking.reveal} />;
}

function Predict({ saved, onChanged, onSaved }: { saved: string; onChanged: () => void; onSaved: () => void }) {
  const [text, setText] = useState("");
  const [editing, setEditing] = useState(false);
  const [failed, setFailed] = useState("");
  if (saved !== "" && !editing) {
    return (
      <div className="predict">
        <blockquote>{saved}</blockquote>
        <Button tone="secondary" onClick={() => { setText(saved); setEditing(true); }}>Change my prediction</Button>
      </div>
    );
  }
  const save = () => post("/api/predict", { text }).then(() => (setEditing(false), setFailed(""), onChanged(), onSaved()), (caught) => setFailed(why(caught)));
  return (
    <div className="predict">
      <Field label="In your own words, why is this happening?" note="Write it before you see any options.">
        {(props) => <textarea {...props} rows={4} value={text} onChange={(event) => setText(event.target.value)} />}
      </Field>
      {failed && <p role="alert">{failed}</p>}
      <Button disabled={text.trim() === ""} onClick={() => void save()}>Save my prediction</Button>
    </div>
  );
}
