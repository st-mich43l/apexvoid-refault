import { useEffect, useState, type ReactNode } from "react";
import { Answered, ChoiceForm, Hints, Step, ValueForm } from "../../src/case/parts";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import { Field } from "../../src/ui/Field";
import { post, why, type Lab, type Question } from "./api";

const TITLES = ["What does the system show?", "What do you think is wrong?", "What is the cause?", "Fix it", "How would you catch it earlier?", "Compare your fix"];

/** The six steps of a lab, in the order of `refault status`. */
export function Steps({ lab, onChanged, onCompare }: { lab: Lab; onChanged: () => void; onCompare: () => void }) {
  const unlocked = lab.prediction !== "" || lab.passed;
  const first = lab.steps.findIndex((one) => !one.done);
  const current = first < 0 ? lab.steps.length - 1 : first;
  // The current step opens by itself. Nothing closes under the learner's eyes.
  const [open, setOpen] = useState<number[]>([current]);
  useEffect(() => setOpen((before) => (before.includes(current) ? before : [...before, current])), [current]);

  const step = (i: number, closed: boolean, children: ReactNode) => (
    <Step number={i + 1} title={TITLES[i]} done={lab.steps[i].done} state={closed ? "after your prediction" : lab.steps[i].detail} closed={closed} open={open.includes(i)}
      onToggle={closed ? undefined : () => setOpen((before) => (before.includes(i) ? before.filter((one) => one !== i) : [...before, i]))}>
      {children}
    </Step>
  );
  const questions = (stage: Question["stage"]) => lab.questions.filter((one) => one.stage === stage).map((one) => <Asked key={one.id} question={one} onChanged={onChanged} />);

  return (
    <section className="ask" aria-label="Steps">
      {step(0, false, (
        <>
          <p className="muted">Look around before you change anything, in the logs, the files and a shell.</p>
          {questions("evidence")}
        </>
      ))}
      {step(1, false, <Predict saved={lab.prediction} onChanged={onChanged} />)}
      {step(2, !unlocked, questions("cause"))}
      {step(3, false, <p className="muted">Change the files, then choose <strong>Check my fix</strong>. The checks replay the failure against what you saved.</p>)}
      {step(4, !unlocked, questions("prevention"))}
      {step(5, false, (
        <>
          <p className="muted">One way to repair it, beside your files, and what happened in the real outage.</p>
          <Button tone="secondary" onClick={onCompare}>Compare with the reference</Button>
        </>
      ))}
      <div className="step">
        <h2 className="hints-title">Hints</h2>
        <LabHints lab={lab} onChanged={onChanged} />
      </div>
    </section>
  );
}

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

function Asked({ question, onChanged }: { question: Question; onChanged: () => void }) {
  const [said, setSaid] = useState<ReactNode>();

  if (question.solved || question.revealed) {
    return (
      <Answered prompt={question.prompt}>
        <p><strong>{question.revealed && !question.solved ? "Shown" : "Right"}: {question.answer}</strong></p>
        <p><Text>{question.explanation ?? ""}</Text></p>
      </Answered>
    );
  }

  const answer = async (value: string) => {
    setSaid("Checking your answer.");
    try {
      const mark = await post<{ correct: boolean; feedback: string }>("/api/answer", { id: question.id, value });
      setSaid(mark.correct ? undefined : <p><strong>Not that.</strong> <Text>{mark.feedback}</Text></p>);
      onChanged();
    } catch (caught) {
      setSaid(<p>{why(caught)}</p>);
    }
  };
  const show = () => post("/api/reveal", { id: question.id }).then(onChanged, (caught) => setSaid(<p>{why(caught)}</p>));
  const reveal = question.tried && <Button tone="secondary" onClick={() => void show()}>Show the answer</Button>;

  return question.type === "choice"
    ? <ChoiceForm question={question} said={said} onChange={() => setSaid(undefined)} onAnswer={(value) => void answer(value)} reveal={reveal} />
    : <ValueForm prompt={question.prompt} said={said} onAnswer={(value) => void answer(value)} reveal={reveal} />;
}

function Predict({ saved, onChanged }: { saved: string; onChanged: () => void }) {
  const [text, setText] = useState("");
  const [editing, setEditing] = useState(false);
  const [failed, setFailed] = useState("");
  if (saved !== "" && !editing) {
    return (
      <>
        <blockquote>{saved}</blockquote>
        <Button tone="secondary" onClick={() => { setText(saved); setEditing(true); }}>Change my prediction</Button>
      </>
    );
  }
  const save = () => post("/api/predict", { text }).then(() => (setEditing(false), setFailed(""), onChanged()), (caught) => setFailed(why(caught)));
  return (
    <>
      <Field label="In your own words, why is this happening?" note="Write it before you see any options.">
        {(props) => <textarea {...props} rows={3} value={text} onChange={(event) => setText(event.target.value)} />}
      </Field>
      {failed && <p role="alert">{failed}</p>}
      <Button disabled={text.trim() === ""} onClick={() => void save()}>Save my prediction</Button>
    </>
  );
}
