// Questions shown one at a time: one line once answered, one field to answer,
// and quiet lines for those still to come.
import { useId, useRef, useState, type ReactNode } from "react";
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

/** What a question in the queue is told. */
export type Turn = { current: boolean; focus: boolean; onChoose: () => void; onSettled: (said: string) => void };

/** Several questions, one current at a time. Any open one can be taken next. */
export function Queue<T extends { id: string }>({ items, settled, children }: { items: T[]; settled: (item: T) => boolean; children: (item: T, turn: Turn) => ReactNode }) {
  const [chosen, setChosen] = useState<string>();
  const [said, setSaid] = useState("");
  const moved = useRef(false); // Focus follows the learner, not the page load.
  const open = items.filter((item) => !settled(item));
  const current = open.find((item) => item.id === chosen) ?? open[0];
  return (
    <>
      {items.map((item) => children(item, {
        current: item.id === current?.id,
        focus: moved.current,
        onChoose: () => { moved.current = true; setChosen(item.id); },
        onSettled: (words) => { moved.current = true; setSaid(words); },
      }))}
      <p className="visually-hidden" role="status">{said}</p>
    </>
  );
}
