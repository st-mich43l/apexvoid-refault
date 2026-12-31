import { useState } from "react";
import type { Case, Item } from "../../case/content";
import type { Progress } from "../../case/rules";
import { FAILED, useLoaded } from "./useLoaded";

const GROUPS = [
  { kind: "run", title: "From the running system" },
  { kind: "file", title: "Files in your workspace, read only" },
] as const;

export const recordedOn = (time: string) =>
  `${new Date(time).toLocaleString("en-GB", { day: "numeric", month: "long", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "UTC" })} UTC`;

export function Evidence({ data, progress, onOpen }: { data: Case; progress: Progress; onOpen: (id: string) => void }) {
  return (
    <>
      {GROUPS.map((group) => (
        <div key={group.kind}>
          <h3>{group.title}</h3>
          <ul className="ruled evidence">
            {data.items.filter((item) => item.kind === group.kind).map((item) => (
              <Row key={item.id} data={data} item={item} seen={progress.opened.includes(item.id)} onOpen={onOpen} />
            ))}
          </ul>
        </div>
      ))}
    </>
  );
}

function Row({ data, item, seen, onOpen }: { data: Case; item: Item; seen: boolean; onOpen: (id: string) => void }) {
  const [open, setOpen] = useState(false);
  const [evidence, failed] = useLoaded(open ? data.item[item.id] : undefined);
  const toggle = () => {
    if (!open) onOpen(item.id);
    setOpen(!open);
  };
  return (
    <li>
      <button type="button" className="evidence-name" aria-expanded={open} aria-controls={`evidence-${item.id}`} onClick={toggle}>
        <span aria-hidden="true" className="evidence-sign">{open ? "−" : "+"}</span>
        <span className="evidence-label">{item.name}</span>
        {seen && <span className="evidence-seen">Looked at</span>}
      </button>
      <div id={`evidence-${item.id}`} hidden={!open}>
        {failed && <p role="alert">{FAILED}</p>}
        {evidence && (
          <div className="record">
            {evidence.command ? (
              <>
                <p className="record-where">{evidence.service ? `Run inside the ${evidence.service} service` : "Run on the computer that runs the lab"}</p>
                <p><code className="record-command">{evidence.command}</code></p>
                <p className="record-when">Recorded from the running lab, {recordedOn(data.recordedAt)}</p>
              </>
            ) : (
              <p className="record-when">The file as the broken lab ships it</p>
            )}
            {evidence.leftOut ? <p className="record-when">{evidence.leftOut} earlier lines are left out.</p> : null}
            <div className="record-output" role="group" aria-label={evidence.command ? `Output: ${item.name}` : `Contents: ${item.name}`} tabIndex={0}>
              <pre>{evidence.output || "(no output)"}</pre>
            </div>
          </div>
        )}
      </div>
    </li>
  );
}
