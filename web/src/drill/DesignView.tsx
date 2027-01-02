import { useState } from "react";
import { Segmented } from "../ui/Segmented";
import { Table } from "../ui/Table";
import { aboutComponent, aboutConnection, componentMark, connectionMark, KIND, type Mark } from "./describe.ts";
import { Diagram } from "./Diagram";
import { apply, type Design } from "./model.ts";

const VIEWS = [["diagram", "Diagram"], ["table", "Table"]] as const;

// What differs from the design as given says so under its name, in words.
const marked = (mark: Mark) => mark && <strong className="design-was">{mark[0].toUpperCase() + mark.slice(1)}</strong>;

/** The design with the chosen changes, drawn or as tables, with what differs from the original marked. */
export function DesignView({ design, made }: { design: Design; made: string[] }) {
  const [view, setView] = useState<(typeof VIEWS)[number][0]>("diagram");
  const system = apply(design, made);
  const original = apply(design, []);
  const name = (id: string) => system.components.find((c) => c.id === id)?.name ?? original.components.find((c) => c.id === id)?.name ?? id;
  const link = (c: { from: string; to: string }) => `${name(c.from)} → ${name(c.to)}`;
  const removed = original.connections.filter((c) => !system.connections.some((one) => one.from === c.from && one.to === c.to));

  return (
    <section className="design" aria-labelledby="design-name">
      <header>
        <h2 id="design-name">The design</h2>
        <Segmented label="Show the design as" options={VIEWS} value={view} onChange={setView} />
      </header>
      <p className="muted">{design.request}: {design.load} requests a second. A customer waits {design.patience} seconds.</p>
      {view === "diagram" ? (
        <div className="design-drawn">
          <Diagram design={design} system={system} original={original} />
          <ol className="design-lines">
            {system.connections.map((c) => {
              const mark = connectionMark(original, c);
              return (
                <li key={`${c.from}-${c.to}`}>
                  <strong>{link(c)}</strong>: {aboutConnection(c).join("; ")}
                  {mark && <span className="design-mark">{mark}</span>}
                </li>
              );
            })}
          </ol>
          {removed.map((c) => <p key={`${c.from}-${c.to}`} className="design-gone">Removed: {link(c)}</p>)}
        </div>
      ) : (
        <>
          <h3>Components</h3>
          <Table
            caption="Components of the design"
            head={["Component", "As it is now"]}
            rows={system.components.map((c) => [
              <>{c.name}<span className="design-kind">{KIND[c.kind]}</span>{marked(componentMark(original, c))}</>,
              aboutComponent(design, c).join("; ") || "Not yours to run",
            ])}
          />
          <h3>Connections</h3>
          <Table
            caption="Connections of the design"
            head={["Connection", "What happens"]}
            rows={[
              ...system.connections.map((c) => [<>{link(c)}{marked(connectionMark(original, c))}</>, aboutConnection(c).join("; ")]),
              ...removed.map((c) => [<>{link(c)}{marked("removed")}</>, "No longer there"]),
            ]}
          />
        </>
      )}
    </section>
  );
}
