import { marked } from "marked";
import { useEffect, useRef } from "react";
import { diff, type Line } from "../../src/case/diff";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import type { Comparison } from "./api";

type Row = { yours?: Line; reference?: Line };

/** Puts the lines of a diff in two columns, with changed lines beside each other. */
export function sideBySide(lines: Line[]): Row[] {
  const rows: Row[] = [];
  let removed: Line[] = [], added: Line[] = [];
  const flush = () => {
    for (let i = 0; i < Math.max(removed.length, added.length); i++) rows.push({ yours: removed[i], reference: added[i] });
    removed = [];
    added = [];
  };
  for (const line of lines) {
    if (line.kind === "removed") removed.push(line);
    else if (line.kind === "added") added.push(line);
    else {
      flush();
      rows.push({ yours: line, reference: line });
    }
  }
  flush();
  return rows;
}

type Names = { left: string; right: string };

function Cell({ line, names }: { line?: Line; names: Names }) {
  if (!line) return <td />;
  return (
    <td className={line.kind}>
      {line.kind !== "same" && <span className="visually-hidden">Only in {(line.kind === "removed" ? names.left : names.right).toLowerCase()}: </span>}
      <span aria-hidden="true">{line.kind === "removed" ? "- " : line.kind === "added" ? "+ " : "  "}</span>
      {line.text}
    </td>
  );
}

/** The rows within `context` lines of a change, and how many are left out between them. */
export function near(rows: Row[], context: number): (Row | number)[] {
  const changed = rows.flatMap((row, i) => (row.yours?.kind === "same" && row.reference?.kind === "same" ? [] : [i]));
  const kept: (Row | number)[] = [];
  rows.forEach((row, i) => {
    if (changed.some((at) => Math.abs(at - i) <= context)) kept.push(row);
    else if (typeof kept.at(-1) === "number") kept[kept.length - 1] = (kept.at(-1) as number) + 1;
    else kept.push(1);
  });
  return kept;
}

/** Two versions of a file, line beside line; all of it, or what is near a change. */
export function Sides({ label, before, after, names, context }: { label: string; before: string; after: string; names: Names; context?: number }) {
  const rows = sideBySide(diff(before, after));
  return (
    <div className="sides" tabIndex={0} role="region" aria-label={label}>
      <table>
        <thead>
          <tr><th scope="col">{names.left}</th><th scope="col">{names.right}</th></tr>
        </thead>
        <tbody>
          {(context === undefined ? rows : near(rows, context)).map((row, i) => (typeof row === "number"
            ? <tr key={i}><td colSpan={2} className="skipped">{row} {row === 1 ? "line" : "lines"} the same</td></tr>
            : <tr key={i}><Cell line={row.yours} names={names} /><Cell line={row.reference} names={names} /></tr>))}
        </tbody>
      </table>
    </div>
  );
}

export const YOURS = { left: "Yours", right: "The reference" };

export function Compare({ comparison, onBack }: { comparison: Comparison; onBack: () => void }) {
  const title = useRef<HTMLHeadingElement>(null); // Takes the focus, so that a screen reader says it.
  useEffect(() => {
    title.current?.focus();
    window.scrollTo(0, 0);
  }, []);
  return (
    <main id="main" tabIndex={-1} className="wrap compare">
      <header className="compare-head">
        <h2 ref={title} tabIndex={-1}>{comparison.passed ? "Your fix passed. Compare it." : "Compare your files"}</h2>
        <Button tone="secondary" onClick={onBack}>Back to the lab</Button>
      </header>
      <p className="muted">This is one way to repair it. Other repairs can be just as good.</p>
      {comparison.files.map((file) => (
        <section key={file.name}>
          <h2><code>{file.name}</code></h2>
          <p><Text>{file.why}</Text></p>
          {file.missing && <p><strong>You do not have this file.</strong></p>}
          <Sides label={`Your ${file.name} beside the reference`} before={file.yours} after={file.reference} names={YOURS} />
        </section>
      ))}
      <section>
        <h2>What happened</h2>
        {/* Markdown from the labs built into this program, not user input. */}
        <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(comparison.postmortem, { async: false }) }} />
      </section>
    </main>
  );
}
