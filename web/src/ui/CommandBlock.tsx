import { Fragment, useState } from "react";

/** Commands to copy. Lines wrap at any width. Place it on a graphite ground. */
export function CommandBlock({ lines }: { lines: string[] }) {
  return <div className="commands">{lines.map((line) => <Command key={line} text={line} />)}</div>;
}

function Command({ text }: { text: string }) {
  const [label, setLabel] = useState("Copy");
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setLabel("Copied");
    } catch {
      setLabel("Select it");
    }
    setTimeout(() => setLabel("Copy"), 1600);
  };
  return (
    <div className="command">
      {/* A long path breaks after a slash, not inside a word. */}
      <code>{text.split("/").map((part, i) => <Fragment key={i}>{i > 0 && <>/<wbr /></>}{part}</Fragment>)}</code>
      <button type="button" onClick={copy} aria-label={`${label}: ${text}`}>{label}</button>
    </div>
  );
}
