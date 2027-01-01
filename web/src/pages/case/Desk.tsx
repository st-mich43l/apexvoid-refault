import { marked } from "marked";
import { useDeferredValue, useEffect, useRef, useState } from "react";
import type { Evidence } from "../../case/content";
import { Find, Lines, WrapButton } from "../../case/parts";
import { SideList } from "../../case/sidelist";
import { briefFor, type Lab } from "../../labs";

const BRIEF = "brief";

const when = (iso: string) => new Date(iso).toLocaleString("en-GB", { dateStyle: "long", timeStyle: "short", timeZone: "UTC" });

/** Everything there is to look at. Choosing where to look is part of the work, so nothing here says what matters. */
export function Desk({ lab, evidence, seen, onOpen }: { lab: Lab; evidence: Evidence; seen: string[]; onOpen: (id: string) => void }) {
  const [open, setOpen] = useState(BRIEF);
  const [find, setFind] = useState("");
  const [wrap, setWrap] = useState(true);
  const wanted = useDeferredValue(find.trim());
  const pane = useRef<HTMLDivElement>(null);
  const exhibit = evidence.exhibits.find((one) => one.id === open);
  const file = evidence.files.find((one) => `file:${one.name}` === open);
  const content = exhibit?.output ?? file?.text ?? "";

  const choose = (id: string) => {
    setOpen(id);
    onOpen(id);
  };
  // A log is read from its end, as `refault logs` shows it. A file from its start.
  useEffect(() => {
    if (pane.current) pane.current.scrollTop = exhibit?.command.startsWith("refault logs") ? pane.current.scrollHeight : 0;
  }, [open]);

  const mark = (id: string) => (seen.includes(id) ? "seen" : undefined);
  const groups = [
    { name: "Start here", items: [{ id: BRIEF, title: "The brief" }] },
    { name: "The running system", items: evidence.exhibits.map(({ id, title }) => ({ id, title, mark: mark(id) })) },
    { name: "Your files", items: evidence.files.map(({ name }) => ({ id: `file:${name}`, title: name, mark: mark(`file:${name}`), file: true })) },
  ];
  const title = exhibit?.title ?? file?.name ?? "The brief";

  return (
    <section className="desk" aria-label="Evidence">
      <SideList groups={groups} current={open} onChoose={choose} />
      <div className="desk-view">
        {open === BRIEF ? (
          /* The brief is Markdown from this repository, not user input. */
          <div className="desk-pane desk-brief" ref={pane} tabIndex={0} role="region" aria-label="The brief" dangerouslySetInnerHTML={{ __html: marked.parse(briefFor(lab.id), { async: false }) }} />
        ) : (
          <>
            <div className="desk-head">
              <div>
                <h2>{title}</h2>
                {exhibit && (
                  <p>
                    <code>{exhibit.command}</code>
                    {exhibit.where && <span> in {exhibit.where}</span>}
                  </p>
                )}
              </div>
              <div className="desk-tools">
                <Find text={content} find={find} wanted={wanted} onChange={setFind} />
                <WrapButton wrap={wrap} onChange={setWrap} />
              </div>
            </div>
            {exhibit && exhibit.leftOut > 0 && <p className="desk-note">{exhibit.leftOut} earlier lines are left out.</p>}
            <div className="desk-pane" ref={pane} tabIndex={0} role="region" aria-label={title}>
              <Lines text={content} wanted={wanted} numbered={file !== undefined} log={exhibit?.command.startsWith("refault logs")} wrap={wrap} />
            </div>
          </>
        )}
        <p className="desk-note">{file ? "The file as it was when the system failed." : exhibit ? `Recorded from the running lab on ${when(evidence.recordedAt)} UTC.` : "Everything else here was recorded from the running lab. Look wherever you like, in any order."}</p>
      </div>
    </section>
  );
}
