// Questions shown one at a time: one line once answered, one field to answer,
// and quiet lines for those still to come.
import { useId, useState, type ReactNode } from "react";
import { Said } from "./parts";
import { Text } from "./Text";

/** An answered question, with its explanation on request. */
export function Found({ prompt, answer, revealed, explanation, long = false }: { prompt: string; answer: string; revealed: boolean; explanation: string; long?: boolean }) {
  return (
    <div className={long ? "q done long" : "q done"}>
      <p className="q-prompt">{prompt}</p>
      <p className="q-answer">
        <span className="visually-hidden">Answer: </span>
        <strong><Text>{answer}</Text></strong>
        {revealed && <small>shown to you</small>}
      </p>
      <details>
        <summary>Why</summary>
        <p><Text>{explanation}</Text></p>
      </details>
    </div>
  );
}

/** The question being answered, with Check inside its field. */
export function Asking({ prompt, said, onAnswer, reveal, focus }: { prompt: string; said?: ReactNode; onAnswer: (value: string) => void; reveal?: ReactNode; focus: boolean }) {
  const id = useId();
  const [text, setText] = useState("");
  return (
    <form className="q current value" onSubmit={(event) => { event.preventDefault(); if (text.trim()) onAnswer(text); }}>
      <label htmlFor={id}>{prompt}</label>
      <div className="check-field">
        <input id={id} type="text" value={text} autoComplete="off" spellCheck={false} autoFocus={focus} onChange={(event) => setText(event.target.value)} />
        <button type="submit">Check</button>
      </div>
      <Said>{said}</Said>
      {reveal}
    </form>
  );
}

/** A question still to come. Any of them can be taken next. */
export function Later({ prompt, onChoose }: { prompt: string; onChoose: () => void }) {
  return (
    <div className="q later">
      <button type="button" onClick={onChoose}>{prompt}</button>
    </div>
  );
}
