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

function Cell({ line }: { line?: Line }) {
  if (!line) return <td />;
  return (
    <td className={line.kind}>
      {line.kind !== "same" && <span className="visually-hidden">{line.kind === "removed" ? "Only in yours: " : "Only in the reference: "}</span>}
      <span aria-hidden="true">{line.kind === "removed" ? "- " : line.kind === "added" ? "+ " : "  "}</span>
      {line.text}
    </td>
  );
}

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
          <div className="sides" tabIndex={0} role="region" aria-label={`Your ${file.name} beside the reference`}>
            <table>
              <thead>
                <tr><th scope="col">Yours</th><th scope="col">The reference</th></tr>
              </thead>
              <tbody>
                {sideBySide(diff(file.yours, file.reference)).map((row, i) => <tr key={i}><Cell line={row.yours} /><Cell line={row.reference} /></tr>)}
              </tbody>
            </table>
          </div>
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
