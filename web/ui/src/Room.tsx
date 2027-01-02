import { marked } from "marked";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { CaseHeader, StepNav } from "../../src/case/header";
import { SideList } from "../../src/case/sidelist";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import { trackName } from "../../src/ui/levels";
import { get, post, Refused, why, type Comparison, type Job, type Lab } from "./api";
import { ACTING, Confirm, JobOutput } from "./bits";
import { Compare } from "./Compare";
import { Files, forget, labFiles } from "./Files";
import { Logs } from "./Logs";
import { NAMES, Steps } from "./Steps";
import { closeShells, Terminals } from "./Terminals";

type Side = "system" | "questions"; // On a phone one of the two shows at a time.

/** A running lab: what it is about on one side, the system on the other. */
export function Room({ id, job, tick, onJob, onStart }: { id: string; job: Job | null; tick: number; onJob: (job: Job) => void; onStart: (id: string) => void }) {
  const [lab, setLab] = useState<Lab>();
  const [error, setError] = useState("");
  const [open, setOpen] = useState("terminal"); // What the side list shows.
  const [file, setFile] = useState("");
  const [files, setFiles] = useState<string[]>([]);
  const [view, setView] = useState(0); // The step shown. 0 until the lab has loaded.
  const [side, setSide] = useState<Side>("system");
  const [dirty, setDirty] = useState<string[]>([]);
  const [confirm, setConfirm] = useState<{ text: string; yes: string; then: () => void }>();
  const [comparison, setComparison] = useState<Comparison>();
  const [generation, setGeneration] = useState(0); // A reset replaces every file.
  const [checking, setChecking] = useState(0);

  const load = useCallback(() => get<Lab>("/api/lab").then((found) => (setLab(found), setError("")), (caught) => setError(why(caught))), []);
  useEffect(() => void load(), [load, tick]);
  const changed = () => void load();

  useEffect(() => {
    if (lab) document.title = `${lab.title} | Refault`;
  }, [lab?.title]);

  const compare = async (agreed = false) => {
    try {
      setComparison(await post<Comparison>("/api/solution", { confirm: agreed }));
      changed();
    } catch (caught) {
      if (caught instanceof Refused && caught.body.confirm) setConfirm({ text: caught.body.confirm, yes: "Show the reference", then: () => void compare(true) });
      else setError(why(caught));
    }
  };

  // A lab opens at its first unfinished step, and stays where the learner goes.
  useEffect(() => {
    if (lab && view === 0) setView(firstOpen(lab));
  }, [lab, view]);

  // A check started here opens the comparison when it passes.
  useEffect(() => {
    if (!checking || !job || job.id !== checking || job.running) return;
    setChecking(0);
    if (job.error) return;
    void get<Lab>("/api/lab").then((found) => {
      setLab(found);
      if (found.lastCheck?.failed === 0) void compare();
    });
  }, [job, checking]);

  const action = async (path: string, body: object = {}) => {
    setError("");
    try {
      return (await post<{ job: Job }>(path, body)).job;
    } catch (caught) {
      if (caught instanceof Refused && caught.body.confirm) {
        const warned = dirty.length > 0 ? ` You also have unsaved edits in ${dirty.join(", ")}.` : "";
        setConfirm({ text: caught.body.confirm + warned, yes: "Reset the lab", then: () => void reset(true) });
      } else setError(why(caught));
    }
  };
  const choose = (id: string) => {
    setOpen(id);
    if (id.startsWith("file:")) setFile(id.slice(5));
  };
  const show = (which: string) => {
    choose(which);
    setSide("system");
  };
  const check = async () => {
    const started = await action("/api/check");
    if (!started) return;
    show("checks");
    setChecking(started.id);
    onJob(started);
  };
  const stop = async () => {
    const started = await action("/api/stop");
    if (started) (show("checks"), onJob(started));
  };
  const reset = async (agreed = false) => {
    const started = await action("/api/reset", { confirm: agreed });
    if (!started) return;
    forget(id);
    closeShells(id);
    setGeneration((before) => before + 1);
    setView(1);
    show("checks");
    onJob(started);
  };

  if (!lab) return <main id="main" tabIndex={-1} className="wrap">{error ? <p role="alert">{error}</p> : <p role="status">Loading the lab.</p>}</main>;

  const busy = job?.running ?? false;
  const mine = job?.lab === id ? job : null;
  const running = lab.running.length > 0;
  const last = lab.lastCheck;
  const verdict = busy
    ? job!.drill ? "A drill is being checked." : `${ACTING[job!.kind]}…`
    : last
      ? last.failed === 0
        ? `Last check: all ${last.results.length} passed`
        : `Last check: ${last.results.length - last.failed} of ${last.results.length} passed`
      : lab.passed
        ? `Passed: ${lab.progress}`
        : "Not checked yet";

  const unlocked = lab.prediction !== "" || lab.passed;
  const step = view || firstOpen(lab);
  const steps = (current: number, go: (step: number) => void) => (
    <StepNav names={NAMES} view={current} done={lab.steps.map((one) => one.done)} reachable={[true, true, unlocked, true, unlocked, true]} onChoose={go} />
  );
  const header = (current: number, go: (step: number) => void, end?: ReactNode) => (
    <CaseHeader back={{ href: "#labs", label: "Labs" }} title={lab.title} end={end}>{steps(current, go)}</CaseHeader>
  );
  const groups = [
    { name: "Start here", items: [{ id: "brief", title: "The brief" }] },
    { name: "The running system", items: [{ id: "terminal", title: "Terminal" }, { id: "logs", title: "Logs" }, { id: "checks", title: "Check results" }] },
    { name: "Your files", items: files.map((name) => ({ id: `file:${name}`, title: name, mark: dirty.includes(name) ? "unsaved" : undefined, file: true })) },
  ];
  const pane = (shown: boolean, children: ReactNode) => <div className="pane" hidden={!shown}>{children}</div>;

  return (
    <>
      <div hidden={comparison !== undefined} className={`case ui-case shows-${side === "system" ? "evidence" : "questions"}`}>
        {header(step, (next) => (setView(next), setSide("questions")), (
          <>
            {running && <Button tone="secondary" disabled={busy} onClick={() => void stop()}>Stop</Button>}
            <Button tone="secondary" disabled={busy} onClick={() => void reset()}>Reset</Button>
          </>
        ))}
        {error && <p className="problem" role="alert">{error}</p>}
        <main id={comparison ? undefined : "main"} tabIndex={-1} className="case-main">
          <section className="desk" aria-label="The system">
            <SideList groups={groups} current={open} onChoose={choose} />
            <div className="desk-view">
              {!running && !busy && (
                <div className="problem">
                  <strong>This lab is not running.</strong>
                  <p>Start it again to go on. Your files are kept.</p>
                  <Button onClick={() => onStart(lab.id)}>Start the lab</Button>
                </div>
              )}
              {pane(open === "brief", (
                <div className="desk-pane desk-brief" tabIndex={0} role="region" aria-label="The brief">
                  <p>{lab.summary}</p>
                  <p className="facts"><span>{trackName[lab.track]}</span><span>{lab.level}</span><span>about {lab.minutes} min</span><span>{lab.memory} MB of memory</span></p>
                  {/* Markdown from the labs built into this program, not user input. */}
                  <div dangerouslySetInnerHTML={{ __html: marked.parse(lab.brief, { async: false }) }} />
                </div>
              ))}
              {pane(open === "terminal", <Terminals lab={id} services={lab.services} preferred={lab.shell} shown={open === "terminal" && comparison === undefined} running={running && !(busy && mine)} />)}
              {pane(open === "logs", <Logs services={lab.services} shown={open === "logs"} tick={tick} />)}
              {pane(open.startsWith("file:"), <Files key={generation} source={labFiles(id)} workspace={lab.workspace} name={file} shown={open.startsWith("file:") && !busy} tick={tick} onNames={setFiles} onDirty={setDirty} />)}
              {pane(open === "checks", (
                <>
                  <div className="desk-head repeats-list">
                    <div>
                      <h2>Check results</h2>
                      <p>The checks replay the failure against your saved files.</p>
                    </div>
                  </div>
                  <div className="desk-pane" tabIndex={0} role="region" aria-label="Check results">
                    {mine && (mine.running || mine.error || mine.kind !== "check") && <JobOutput job={mine} title={lab.title} />}
                    <Results lab={lab} busy={busy} />
                  </div>
                </>
              ))}
            </div>
          </section>
          <div className="check-bar">
            <div>
              <p role="status">{verdict}</p>
              {dirty.length > 0 && <p className="muted">The check reads what is saved. Unsaved: {dirty.join(", ")}.</p>}
            </div>
            <button type="button" className="button button-signal" disabled={busy} onClick={() => void check()}>Check my fix</button>
          </div>
          <Steps key={generation} lab={lab} view={step} go={setView} onChanged={changed} onCompare={() => void compare()} />
        </main>
        <div className="case-tabs" role="group" aria-label="Show">
          <button type="button" aria-pressed={side === "system"} onClick={() => setSide("system")}>System</button>
          <button type="button" aria-pressed={side === "questions"} onClick={() => setSide("questions")}>Questions</button>
        </div>
      </div>
      {comparison && (
        <>
          {header(6, (next) => (setComparison(undefined), setView(next), setSide("questions")))}
          <Compare comparison={comparison} onBack={() => setComparison(undefined)} />
        </>
      )}
      {confirm && <Confirm text={confirm.text} yes={confirm.yes} onYes={() => { setConfirm(undefined); confirm.then(); }} onNo={() => setConfirm(undefined)} />}
    </>
  );
}

/** The first step still to do, from 1. The last when all are done. */
const firstOpen = (lab: Lab) => {
  const index = lab.steps.findIndex((one) => !one.done);
  return index < 0 ? lab.steps.length : index + 1;
};

function Results({ lab, busy }: { lab: Lab; busy: boolean }) {
  const results = lab.lastCheck?.results;
  if (!results) {
    return (
      <>
        <p>{busy ? "The checks:" : "Check my fix runs these checks:"}</p>
        <ul className="results">{lab.checks.map((one) => <li key={one.id}>{one.title}</li>)}</ul>
      </>
    );
  }
  return (
    <ul className="results">
      {results.map((one) => (
        <li key={one.id} className={one.passed ? "passed" : "failed"}>
          <strong>{one.passed ? "Passed" : "Failed"}:</strong> <Text>{one.title}</Text>
          {!one.passed && one.output && <pre>{one.output}</pre>}
        </li>
      ))}
    </ul>
  );
}
