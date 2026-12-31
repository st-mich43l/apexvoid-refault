import { marked } from "marked";
import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from "react";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import { get, post, Refused, why, type Comparison, type Job, type Lab } from "./api";
import { ACTING, Confirm, JobOutput } from "./bits";
import { Compare } from "./Compare";
import { Files, forget } from "./Files";
import { Logs } from "./Logs";
import { Steps } from "./Steps";

const TABS = ["Terminal", "Files", "Logs", "Checks"] as const;
type Tab = (typeof TABS)[number];

/** A running lab: what it is about on one side, the system on the other. */
export function Room({ id, job, tick, onJob, onStart }: { id: string; job: Job | null; tick: number; onJob: (job: Job) => void; onStart: (id: string) => void }) {
  const [lab, setLab] = useState<Lab>();
  const [error, setError] = useState("");
  const [tab, setTab] = useState<Tab>("Files");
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
  // On a narrow screen the panel is far below the button that was chosen.
  const show = (which: Tab) => {
    setTab(which);
    requestAnimationFrame(() => document.getElementById(`panel-${which}`)?.scrollIntoView({ block: "nearest" }));
  };
  const check = async () => {
    const started = await action("/api/check");
    if (!started) return;
    show("Checks");
    setChecking(started.id);
    onJob(started);
  };
  const stop = async () => {
    const started = await action("/api/stop");
    if (started) (show("Checks"), onJob(started));
  };
  const reset = async (agreed = false) => {
    const started = await action("/api/reset", { confirm: agreed });
    if (!started) return;
    forget(id);
    setGeneration((before) => before + 1);
    show("Checks");
    onJob(started);
  };

  if (!lab) return <main id="main" tabIndex={-1} className="wrap">{error ? <p role="alert">{error}</p> : <p role="status">Loading the lab.</p>}</main>;

  const busy = job?.running ?? false;
  const mine = job?.lab === id ? job : null;
  const running = lab.running.length > 0;
  const last = lab.lastCheck;
  const verdict = busy
    ? `${ACTING[job!.kind]}…`
    : last
      ? last.failed === 0
        ? `Last check: all ${last.results.length} passed`
        : `Last check: ${last.results.length - last.failed} of ${last.results.length} passed`
      : lab.passed
        ? `Passed: ${lab.progress}`
        : "Not checked yet";

  return (
    <>
      <div hidden={comparison !== undefined} className="ui-page">
        <header className="ui-head">
          <a className="wordmark" href="#labs">Refault</a>
          <h1>{lab.title}</h1>
          <a className="text-link" href="#labs">All labs</a>
          {running && <Button tone="secondary" disabled={busy} onClick={() => void stop()}>Stop</Button>}
          <Button tone="secondary" disabled={busy} onClick={() => void reset()}>Reset</Button>
        </header>
        {error && <p className="problem" role="alert">{error}</p>}
        <main id="main" tabIndex={-1} className="ui-room">
          <section className="ui-side" aria-label="The lab">
            <p className="lead">{lab.summary}</p>
            <p className="facts"><span>{lab.track}</span><span>{lab.level}</span><span>about {lab.minutes} min</span><span>{lab.memory} MB of memory</span></p>
            {!running && !busy && (
              <div className="problem">
                <strong>This lab is not running.</strong>
                <p>Start it again to go on. Your files are kept.</p>
                <Button onClick={() => onStart(lab.id)}>Start the lab</Button>
              </div>
            )}
            <details className="brief" open>
              <summary>The brief</summary>
              {/* Markdown from the labs built into this program, not user input. */}
              <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(lab.brief, { async: false }) }} />
            </details>
            <Steps lab={lab} onChanged={changed} onCompare={() => void compare()} />
          </section>

          <section className="ui-work" aria-label="The system">
            <Tabs tab={tab} onChoose={setTab} />
            <Panel name="Terminal" tab={tab}>
              <div className="desk-pane" tabIndex={0} role="region" aria-label="Terminal">
                <p>The terminal comes with the next version. Until then, open a shell from your own terminal:</p>
                <pre>refault shell</pre>
                <p>It opens a shell in <code>{lab.shell}</code>. Name another service after it: {lab.services.join(", ")}.</p>
              </div>
            </Panel>
            <Panel name="Files" tab={tab}>
              <Files key={generation} lab={id} workspace={lab.workspace} shown={tab === "Files" && !busy} tick={tick} onDirty={setDirty} />
            </Panel>
            <Panel name="Logs" tab={tab}>
              <Logs services={lab.services} shown={tab === "Logs"} tick={tick} />
            </Panel>
            <Panel name="Checks" tab={tab}>
              <div className="desk-pane" tabIndex={0} role="region" aria-label="Check results">
                {mine && (mine.running || mine.error || mine.kind !== "check") && <JobOutput job={mine} title={lab.title} />}
                <Results lab={lab} busy={busy} />
              </div>
            </Panel>
            <div className="check-bar">
              <div>
                <p role="status">{verdict}</p>
                {dirty.length > 0 && <p className="muted">The check reads what is saved. Unsaved: {dirty.join(", ")}.</p>}
              </div>
              <button type="button" className="button button-signal" disabled={busy} onClick={() => void check()}>Check my fix</button>
            </div>
          </section>
        </main>
      </div>
      {comparison && <Compare comparison={comparison} onBack={() => setComparison(undefined)} />}
      {confirm && <Confirm text={confirm.text} yes={confirm.yes} onYes={() => { setConfirm(undefined); confirm.then(); }} onNo={() => setConfirm(undefined)} />}
    </>
  );
}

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

function Tabs({ tab, onChoose }: { tab: Tab; onChoose: (tab: Tab) => void }) {
  const list = useRef<HTMLDivElement>(null);
  const keys = (event: KeyboardEvent) => {
    const at = TABS.indexOf(tab);
    const to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: TABS.length - 1 }[event.key];
    if (to === undefined) return;
    event.preventDefault();
    const next = TABS[(to + TABS.length) % TABS.length];
    onChoose(next);
    list.current?.querySelector<HTMLButtonElement>(`#tab-${next}`)?.focus();
  };
  return (
    <div className="tabs" role="tablist" aria-label="The system" ref={list} onKeyDown={keys}>
      {TABS.map((one) => (
        <button key={one} id={`tab-${one}`} type="button" role="tab" aria-selected={tab === one} aria-controls={`panel-${one}`} tabIndex={tab === one ? 0 : -1} onClick={() => onChoose(one)}>{one}</button>
      ))}
    </div>
  );
}

// A hidden panel stays in the page, so that unsaved edits survive a change of tab.
const Panel = ({ name, tab, children }: { name: Tab; tab: Tab; children: React.ReactNode }) => (
  <div className="panel-body" id={`panel-${name}`} role="tabpanel" aria-labelledby={`tab-${name}`} hidden={tab !== name}>{children}</div>
);
