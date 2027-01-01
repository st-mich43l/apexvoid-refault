import { marked } from "marked";
import { useEffect } from "react";
import { briefFor, trackName, type Lab } from "../labs";
import { usePracticeData } from "../practiceData";
import { Button } from "../ui/Button";
import { CommandBlock } from "../ui/CommandBlock";
import { Panel } from "../ui/Panel";
import { RuledList } from "../ui/RuledList";
import { Table } from "../ui/Table";
import { TextLink } from "../ui/TextLink";

type Step = { name: string; text: string; lines: string[] };

const steps = (id: string): Step[] => [
  { name: "Start", text: "With the runner installed, start the lab.", lines: [`refault start ${id}`] },
  { name: "Investigate", text: "Answer questions about what the running system shows.", lines: ["refault questions"] },
  { name: "Predict", text: "Write down the cause before you see any options.", lines: ['refault predict "what you think is wrong"'] },
  { name: "Diagnose", text: "Choose the cause with refault answer cause and an option. A wrong choice points you to evidence against it. When you are stuck, ask for a hint.", lines: ["refault hint"] },
  { name: "Fix", text: "Edit the files in your own editor. The checks replay the failure.", lines: ["refault check"] },
  { name: "Prevent", text: "Choose the signal that would have caught it, with refault answer prevention and an option.", lines: [] },
  { name: "Compare", text: "See your files beside a reference fix, with the reason for each change.", lines: ["refault solution"] },
];

export function LabPage({ lab }: { lab: Lab }) {
  useEffect(() => {
    document.title = `${lab.title} | Refault`;
  }, [lab]);

  const started = usePracticeData().cases[lab.id] !== undefined;

  return (
    <article>
      <header className="wrap lab-head">
        <h1>{lab.title}</h1>
        <p className="lead">{lab.summary}</p>
        <div className="lab-start">
          {lab.investigate && <Button href={`/labs/${lab.id}/investigate`}>{started ? "Continue investigating" : "Investigate now"}</Button>}
          <Button href="#work" tone={lab.investigate ? "secondary" : "primary"}>Run it on your computer</Button>
        </div>
        {lab.investigate && <p className="lab-start-note">Investigate here with nothing to install: study what the real broken system showed, and find the cause. Run it on your computer to fix it.</p>}
      </header>
      <div className="wrap lab-body">
        {/* The brief is Markdown from this repository, not user input. */}
        <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(briefFor(lab.id), { async: false }) }} />
        <div className="actions" id="work">
          <Panel tone="graphite">
            <h2>Fix it on your computer</h2>
            <div className="in-browser">
              <h3>In your browser</h3>
              <p>Set up your computer once, then open the runner and start this lab. The brief, a terminal, your files and the checks are on one page.</p>
              <CommandBlock lines={["refault ui"]} />
              <TextLink href="/install">Set up your computer</TextLink>
            </div>
            <details className="with-commands">
              <summary>Or work with commands, step by step</summary>
              <RuledList items={steps(lab.id)} itemKey={(step) => step.name} className="steps">
                {(step) => (
                  <>
                    <h3>{step.name}</h3>
                    <p>{step.text}</p>
                    {step.lines.length > 0 && <CommandBlock lines={step.lines} />}
                  </>
                )}
              </RuledList>
            </details>
          </Panel>
          <Table
            caption="About this lab"
            rows={[
              ["Track", trackName[lab.track]],
              ["Level", lab.level],
              ["Time", `About ${lab.minutes} minutes`],
              ["Memory", `${lab.memory} MB`],
              ...(lab.elevated ? [["Permissions", "Runs a container with wide permissions. refault asks before it starts."]] : []),
              ["You practise", <ul className="plain">{lab.skills.map((skill) => <li key={skill}>{skill}</li>)}</ul>],
            ]}
          />
          <div className="spoilers">
            <details>
              <summary>Show what the checks test</summary>
              <ul>{lab.checks.map((check) => <li key={check.id}>{check.title}</li>)}</ul>
            </details>
            <details>
              <summary>Show the real outage (spoiler)</summary>
              <p><TextLink href={lab.source.url}>{lab.source.name}</TextLink></p>
            </details>
          </div>
        </div>
      </div>
    </article>
  );
}
