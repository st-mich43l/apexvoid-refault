// The pieces of investigating a lab that the website's case page and `refault ui`
// share. They show and collect; marking is done by whoever uses them.
import { useMemo, useState, type ClipboardEvent, type ReactNode } from "react";
import { Button } from "../ui/Button";
import { Choices } from "../ui/Choices";
import { readLog, type Log } from "./log";
import { Text } from "./Text";

/** Says what happened to the last answer. It is always there, so that a screen reader hears a change. */
export const Said = ({ children }: { children?: ReactNode }) => <div className="said" role="status">{children}</div>;

/** A question answered by choosing. */
export function ChoiceForm({ question, said, onChange, onAnswer, reveal }: {
  question: { id: string; prompt: string; options?: { id: string; text: string }[] };
  said?: ReactNode;
  onChange: () => void;
  onAnswer: (option: string) => void;
  reveal?: ReactNode;
}) {
  const [value, setValue] = useState("");
  return (
    <div className="choice-question">
      <Choices legend={question.prompt} name={question.id} value={value} onChange={(next) => { setValue(next); onChange(); }} options={(question.options ?? []).map((one) => ({ value: one.id, label: one.text }))} />
      <Said>{said}</Said>
      <div className="buttons">
        <Button disabled={value === ""} onClick={() => onAnswer(value)}>Answer</Button>
        {reveal}
      </div>
    </div>
  );
}

/** The hints taken so far, and the way to the next one. */
export function Hints({ hints, total, onMore, note }: { hints: string[]; total: number; onMore: () => void; note?: string }) {
  const used = hints.length;
  return (
    <div className="hints">
      <div role="status">{used > 0 && <ol>{hints.map((hint) => <li key={hint}><Text>{hint}</Text></li>)}</ol>}</div>
      {used > 0 && note && <p className="muted">{note}</p>}
      {used < total
        ? <Button tone="secondary" onClick={onMore}>{used === 0 ? "Give me a hint" : `Another hint (${used} of ${total} used)`}</Button>
        : <p className="muted">There are no more hints.</p>}
    </div>
  );
}

const matches = (line: string, wanted: string) => wanted !== "" && line.toLowerCase().includes(wanted.toLowerCase());

/** Whether long lines are wrapped. */
export const WrapButton = ({ wrap, onChange }: { wrap: boolean; onChange: (wrap: boolean) => void }) => (
  <button type="button" className="desk-wrap" aria-pressed={wrap} onClick={() => onChange(!wrap)}>Wrap lines</button>
);

/** A search box over text that is shown beside it. */
export function Find({ text, find, wanted, onChange }: { text: string; find: string; wanted: string; onChange: (text: string) => void }) {
  const count = useMemo(() => text.split("\n").filter((line) => matches(line, wanted)).length, [text, wanted]);
  return (
    <div className="desk-find">
      <label>Find <input type="search" value={find} onChange={(event) => onChange(event.target.value)} spellCheck={false} /></label>
      <span role="status">{wanted === "" ? "" : count === 1 ? "1 line" : `${count} lines`}</span>
    </div>
  );
}

/**
 * Output or a file, with what was searched for marked. A log gets a column for
 * its times and loses the container name that every line repeats. Copying
 * several lines gives them as recorded.
 */
export function Lines({ text, wanted, numbered, log = false, wrap = false }: { text: string; wanted: string; numbered: boolean; log?: boolean; wrap?: boolean }) {
  const shown = useMemo<Log>(
    () => (log ? readLog(text) : { width: 0, lines: text.replace(/\n$/, "").split("\n").map((line) => ({ full: line, text: line })) }),
    [text, log],
  );
  if (text.trim() === "") return <p className="desk-empty">{numbered ? "This file is empty." : "It printed nothing."}</p>;
  const classes = [numbered && "numbered", wrap && "wrapped", shown.width && `times times-${shown.width}`].filter(Boolean).join(" ");

  const copy = (event: ClipboardEvent<HTMLPreElement>) => {
    const selection = window.getSelection();
    if (!selection || selection.rangeCount === 0 || selection.isCollapsed) return;
    const range = selection.getRangeAt(0);
    const touched = [...event.currentTarget.children].flatMap((element, index) => {
      if (!range.intersectsNode(element)) return [];
      const part = document.createRange();
      part.selectNodeContents(element);
      if (range.compareBoundaryPoints(Range.START_TO_START, part) > 0) part.setStart(range.startContainer, range.startOffset);
      if (range.compareBoundaryPoints(Range.END_TO_END, part) < 0) part.setEnd(range.endContainer, range.endOffset);
      return part.toString().trim() === "" ? [] : [index];
    });
    // Within one line, copy just what is selected.
    if (touched.length < 2) return;
    event.clipboardData.setData("text/plain", shown.lines.slice(touched[0], touched[touched.length - 1] + 1).map((line) => line.full).join("\n"));
    event.preventDefault();
  };

  return (
    <pre className={classes || undefined} onCopy={copy}>
      {shown.lines.map((line, i) => {
        const hit = matches(line.full, wanted);
        const marked = (part: string) => (matches(part, wanted) ? <Marked line={part} wanted={wanted} /> : part);
        return (
          <span key={i} className={hit ? "line hit" : "line"}>
            {line.time !== undefined && <span className="time">{marked(line.time)} </span>}
            {marked(line.text)}{"\n"}
          </span>
        );
      })}
    </pre>
  );
}

function Marked({ line, wanted }: { line: string; wanted: string }) {
  const at = line.toLowerCase().indexOf(wanted.toLowerCase());
  return <>{line.slice(0, at)}<mark>{line.slice(at, at + wanted.length)}</mark>{line.slice(at + wanted.length)}</>;
}
