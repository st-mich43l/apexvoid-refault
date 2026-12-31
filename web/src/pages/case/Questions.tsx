import { useState, type FormEvent } from "react";
import type { Case } from "../../case/content";
import { answer, locked, mark, reveal, shown, type Check, type Progress, type Question } from "../../case/rules";
import { Button } from "../../ui/Button";
import { Choices } from "../../ui/Choices";
import { Field } from "../../ui/Field";
import { ticks } from "./ticks";
import { FAILED, useLoaded } from "./useLoaded";

export type Edit = (change: (progress: Progress) => void) => void;
type Props = { data: Case; question: Question; progress: Progress; edit: Edit };

/** Marks with the material of one question, which loads at the first use. */
function useMarking({ data, question, progress, edit }: Props) {
  const saved = progress.answers[question.id];
  const [check, failed] = useLoaded(saved ? data.check[question.id] : undefined);
  const [problem, setProblem] = useState("");

  async function apply(change: (progress: Progress, check: Check) => void) {
    setProblem("");
    try {
      const { default: found } = await data.check[question.id]();
      edit((draft) => change(draft, found));
    } catch {
      setProblem(FAILED);
    }
  }

  return {
    saved,
    check,
    problem: failed ? FAILED : problem,
    setProblem,
    give: (value: string) => apply((draft, found) => void answer(draft, question, found, value)),
    show: () => apply((draft, found) => void reveal(draft, question, found)),
  };
}

function Result({ question, saved, check }: { question: Question; saved: Progress["answers"][string] | undefined; check: Check | undefined }) {
  // Present before it has anything to say, so that a screen reader hears it.
  let content = null;
  if (saved && check) {
    if (saved.solved) {
      content = <><p><strong>Right.</strong></p><p>{ticks(check.explanation)}</p></>;
    } else if (saved.revealed) {
      content = <><p><strong>Shown, not found.</strong> The answer: {shown(question, check)}</p><p>{ticks(check.explanation)}</p></>;
    } else if (saved.attempts > 0) {
      const { feedback } = mark(question, check, saved.value);
      content = <><p><strong>{question.type === "choice" ? "Not this one." : "Not that."}</strong></p><p>{ticks(feedback || "Look at the evidence again.")}</p></>;
    }
  }
  return <div className={content ? "result" : undefined} role="status">{content}</div>;
}

export function ValueQuestion(props: Props) {
  const { saved, check, problem, setProblem, give, show } = useMarking(props);
  const [typed, setTyped] = useState<string>();
  const value = typed ?? saved?.value ?? "";
  const done = Boolean(saved?.solved || saved?.revealed);
  const submit = (event?: FormEvent) => {
    event?.preventDefault();
    if (done) return;
    if (value.trim() === "") setProblem("Type an answer first.");
    else give(value);
  };
  return (
    <form className="question" onSubmit={submit}>
      <Field label={props.question.prompt}>
        {(field) => <input {...field} type="text" autoComplete="off" value={value} readOnly={done} onChange={(event) => setTyped(event.target.value)} />}
      </Field>
      {problem && <p role="alert">{problem}</p>}
      {!done && (
        <div className="buttons">
          <Button onClick={() => submit()}>Check the answer</Button>
          <Button tone="secondary" onClick={show}>Show the answer</Button>
        </div>
      )}
      <Result question={props.question} saved={saved} check={check} />
    </form>
  );
}

export function ChoiceQuestion(props: Props) {
  const { data, question, progress } = props;
  const closed = locked(progress, question);
  const [options, failed] = useLoaded(closed ? undefined : data.options);
  const { saved, check, problem, setProblem, give, show } = useMarking(props);
  const [picked, setPicked] = useState<string>();
  const value = picked ?? saved?.value ?? "";
  const done = Boolean(saved?.solved || saved?.revealed);

  if (closed) return <p className="muted">{question.prompt} The options open when you have saved a prediction.</p>;
  return (
    <div className="question">
      {failed && <p role="alert">{FAILED}</p>}
      {options && (
        <>
          <Choices
            legend={question.prompt}
            name={question.id}
            value={value}
            onChange={setPicked}
            disabled={done}
            options={options[question.id].map((option) => ({ value: option.id, label: option.text }))}
          />
          {problem && <p role="alert">{problem}</p>}
          {!done && (
            <div className="buttons">
              <Button onClick={() => (value ? give(value) : setProblem("Choose one first."))}>Check this choice</Button>
              <Button tone="secondary" onClick={show}>Show the answer</Button>
            </div>
          )}
          <Result question={question} saved={saved} check={check} />
        </>
      )}
    </div>
  );
}
