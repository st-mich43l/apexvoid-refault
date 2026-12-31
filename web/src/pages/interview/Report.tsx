import { useState } from "react";
import { roles } from "virtual:interview";
import { download } from "../../download";
import * as rules from "../../interview/rules";
import type { Interview } from "../../interview/rules";
import { findLab } from "../../labs";
import { Button } from "../../ui/Button";
import { Panel } from "../../ui/Panel";
import { RuledList } from "../../ui/RuledList";
import { TextLink } from "../../ui/TextLink";
import { useWritten } from "./Room";

export function Report({ interview }: { interview: Interview }) {
  const { written, failed } = useWritten(interview, true);
  const [copied, setCopied] = useState("");
  const rows = rules.rows(interview, written ?? {});
  const lab = interview.lab ? findLab(interview.lab) : undefined;
  const role = roles.find((one) => one.id === interview.role);
  const text = () => rules.markdown(interview, rows, { role: role?.name, lab });
  const answered = rows.filter((row) => row.answered).length;

  async function copy() {
    try {
      await navigator.clipboard.writeText(text());
      setCopied("Copied.");
    } catch {
      setCopied("Your browser did not allow copying. Download the file instead.");
    }
  }

  return (
    <>
      <section className="wrap lab-head">
        <h1>Your interview report</h1>
        <p className="lead">
          {rules.findLevel(interview.level)?.name}, {rules.findRound(interview.round)?.name.toLowerCase()}. You answered {answered} of {rows.length}.
        </p>
        <p className="muted">{rules.timeUsed(interview.clock)} Pauses: {interview.pauses}.{role && ` Path: ${role.name}.`}</p>
      </section>

      <div className="wrap report">
        <Panel tone="paper">
          <h2>Rated by you</h2>
          <RuledList items={rows} itemKey={(row) => row.prompt} className="ratings">
            {(row) => (
              <>
                <div className="rated-skill">
                  <h3>{rules.SKILLS[row.skill] ?? row.skill}</h3>
                  <p>{row.rating === "not yet" ? <span className="work-on">Not yet. Work on this</span> : capitalise(rules.verdict(row))}{row.late && " (after the time ended)"}</p>
                </div>
                <div>
                  <p>{row.prompt}</p>
                  {row.notes.trim() && <p className="noted">{row.notes}</p>}
                  {row.followUps.filter((follow) => follow.notes.trim()).map((follow) => (
                    <p key={follow.asked} className="noted"><strong>{follow.asked}</strong> {follow.notes}</p>
                  ))}
                </div>
                <div>
                  {row.nextStep && <><p className="rated-next">To reach {row.nextMark}</p><p className="muted">{row.nextStep}</p></>}
                </div>
              </>
            )}
          </RuledList>
        </Panel>
        <p className="muted">{rules.OWN_RATINGS}</p>
        {failed && <p role="alert">The written examples could not be loaded, so the next steps are missing. Reload the page to try again.</p>}

        <div className="buttons">
          <Button onClick={copy} disabled={!written && !failed}>Copy as Markdown</Button>
          <Button tone="secondary" onClick={() => download(`refault-interview-${interview.id}.md`, text())} disabled={!written && !failed}>Download Markdown</Button>
          <TextLink href="#">New interview</TextLink>
        </div>
        <p role="status">{copied}</p>

        {lab && (
          <p>
            This round was about <a href={`/labs/${lab.id}`}>{lab.title}</a>, from <a href={lab.source.url}>{lab.source.name}</a>.
          </p>
        )}
      </div>
    </>
  );
}

const capitalise = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);
