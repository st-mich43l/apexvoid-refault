// A code or testing drill: the task on one side, the learner's files on the other,
// and a check that runs them in a container on this computer.
import { marked } from "marked";
import { useEffect, useRef, useState } from "react";
import { CaseHeader } from "../../src/case/header";
import { Hints } from "../../src/case/parts";
import { SideList } from "../../src/case/sidelist";
import { Text } from "../../src/case/Text";
import { Button } from "../../src/ui/Button";
import { post, Refused, why, type DrillCase, type DrillChecked, type DrillComparison, type DrillView, type Job } from "./api";
import { Bar, Confirm, JobOutput } from "./bits";
import { Sides, YOURS } from "./Compare";
import { about } from "./Drills";
import { drillFiles, Files, forget, saveAll } from "./Files";

type Side = "files" | "task"; // On a phone one of the two shows at a time.

export function DrillRoom({ drill, job, tick, load, lost, onJob }: {
  drill: DrillView;
  job: Job | null;
  tick: number;
  load: () => Promise<DrillView | undefined>;
  lost: string;
  onJob: (job: Job) => void;
}) {
  const source = drillFiles(drill.id);
  const [file, setFile] = useState(drill.edit[0] ?? "");
  const [files, setFiles] = useState<string[]>([]);
  const [dirty, setDirty] = useState<string[]>([]);
  const [side, setSide] = useState<Side>("task");
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(0); // Counts the writes made around the editor.
  const [saving, setSaving] = useState(false);
  const [generation, setGeneration] = useState(0); // A reset replaces every file.
  const [confirm, setConfirm] = useState<{ text: string; yes: string; then: () => void }>();
  const [comparison, setComparison] = useState<DrillComparison>();

  const busy = job?.running ?? false;
  const mine = job?.drill === drill.id ? job : null;
  const checking = busy && mine?.kind === "check";
  const act = async <T,>(path: string, body: object = {}): Promise<T | undefined> => {
    setError("");
    try {
      return await post<T>(`/api/drill/${path}`, { id: drill.id, ...body });
    } catch (caught) {
      setError(why(caught));
    }
  };

  const start = async () => {
    const started = await act<{ job: Job }>("start");
    if (started) onJob(started.job);
  };
  const check = async () => {
    setError("");
    setSaving(true);
    try {
      const stale = await saveAll(source);
      setSaved((before) => before + 1);
      if (stale.length > 0) {
        setFile(stale[0]);
        setSide("files");
        setError(`Not checked: ${stale.join(", ")} changed on disk after you opened it. Choose which version to keep.`);
        return;
      }
      const started = await act<{ job: Job }>("check");
      if (started) (setSide("task"), onJob(started.job));
    } catch (caught) {
      setError(why(caught));
    } finally {
      setSaving(false);
    }
  };
  const compare = async (agreed = false) => {
    setError("");
    try {
      setComparison(await post<DrillComparison>("/api/drill/solution", { id: drill.id, confirm: agreed }));
      await load();
    } catch (caught) {
      if (caught instanceof Refused && caught.body.confirm) setConfirm({ text: caught.body.confirm, yes: "Show the reference", then: () => void compare(true) });
      else setError(why(caught));
    }
  };
  const reset = async (agreed = false) => {
    setError("");
    try {
      await post("/api/drill/reset", { id: drill.id, confirm: agreed });
      forget(source.of);
      setGeneration((before) => before + 1);
      setComparison(undefined);
      await load();
    } catch (caught) {
      if (caught instanceof Refused && caught.body.confirm) {
        const warned = dirty.length > 0 ? ` You also have unsaved edits in ${dirty.join(", ")}.` : "";
        setConfirm({ text: caught.body.confirm + warned, yes: "Start again", then: () => void reset(true) });
      } else setError(why(caught));
    }
  };

  // The result of a check takes the focus, so that a screen reader says it.
  const result = checking ? null : drill.lastCheck;
  const verdictHead = useRef<HTMLHeadingElement>(null);
  const seen = useRef(drill.lastCheck);
  useEffect(() => {
    if (result && JSON.stringify(result) !== JSON.stringify(seen.current)) verdictHead.current?.focus();
    seen.current = drill.lastCheck;
  }, [drill.lastCheck, checking]);

  const dialog = confirm && <Confirm text={confirm.text} yes={confirm.yes} onYes={() => { setConfirm(undefined); confirm.then(); }} onNo={() => setConfirm(undefined)} />;
  const trouble = (error || lost) && <p className="problem" role="alert">{error || lost}</p>;
  // The task is Markdown from the drills built into this program, not user input.
  const task = <div className="drill-task" dangerouslySetInnerHTML={{ __html: marked.parse(drill.task, { async: false }) }} />;

  if (!drill.started) {
    return (
      <>
        <Bar at="drills" />
        <main id="main" tabIndex={-1} className="wrap drill-intro">
          <p><a className="text-link" href="#drills">All drills</a></p>
          <h1>{drill.title}</h1>
          <p className="lead">{drill.summary}</p>
          <p className="muted">{about(drill)}</p>
          {task}
          {trouble}
          {mine && (mine.running || mine.error) && <JobOutput job={mine} title={drill.title} />}
          <div className="buttons"><Button disabled={busy} onClick={() => void start()}>Start the drill</Button></div>
          <p className="muted">Starting writes the files to a folder of their own, and builds the image the first time.</p>
        </main>
      </>
    );
  }

  if (comparison) {
    return (
      <>
        <CaseHeader back={{ href: "#drills", label: "Drills" }} title={drill.title} />
        <Comparison drill={drill} comparison={comparison} onBack={() => setComparison(undefined)} />
        {dialog}
      </>
    );
  }

  const groups = [
    { name: drill.kind === "testing" ? "Write your tests in" : "Change", items: files.filter((name) => drill.edit.includes(name)) },
    { name: "To read", items: files.filter((name) => !drill.edit.includes(name)) },
  ].map(({ name, items }) => ({ name, items: items.map((one) => ({ id: one, title: one, mark: dirty.includes(one) ? "unsaved" : undefined, file: true })) }));
  const verdict = checking
    ? "Checking…"
    : mine?.error
      ? "The last run did not finish."
      : result
        ? result.passed ? "Last check: passed" : "Last check: not passed yet"
        : drill.passed ? `Passed: ${drill.progress}` : "Not checked yet";

  return (
    <>
      <div className={`case ui-case shows-${side === "files" ? "evidence" : "questions"}`}>
        <CaseHeader back={{ href: "#drills", label: "Drills" }} title={drill.title} end={<Button tone="secondary" disabled={checking} onClick={() => void reset()}>Start again</Button>} />
        {trouble}
        <main id="main" tabIndex={-1} className="case-main">
          <section className="desk drill-files" aria-label="Your files">
            <SideList groups={groups} current={file} onChoose={setFile} />
            <div className="desk-view">
              {!drill.ready && !busy && (
                <div className="problem">
                  <strong>The image for this drill is not built.</strong>
                  <p>Building it needs the network. Your files are kept.</p>
                  <Button onClick={() => void start()}>Build it</Button>
                </div>
              )}
              <div className="pane">
                <Files key={generation} source={source} workspace={drill.workspace} name={file} shown={!checking} tick={tick + saved} onNames={setFiles} onDirty={setDirty} />
              </div>
            </div>
          </section>
          <div className="check-bar">
            <div>
              <p role="status">{verdict}</p>
              {dirty.length > 0 && <p className="muted">A check saves your edits first.</p>}
            </div>
            {checking
              ? <button type="button" className="button button-signal" onClick={() => void act("cancel")}>Cancel the check</button>
              : <button type="button" className="button button-signal" disabled={busy || saving} onClick={() => void check()}>{drill.kind === "testing" ? "Check my tests" : "Check my code"}</button>}
          </div>
          <div className="case-ask">
            <div className="case-ask-scroll">
              <p className="muted">{about(drill)}</p>
              {mine && (mine.running || mine.error) && <JobOutput job={mine} title={drill.title} />}
              {result && <Results drill={drill} result={result} head={verdictHead} />}
              {result?.passed && <Button tone="secondary" onClick={() => void compare()}>Compare with one way to do it</Button>}
              {task}
              <Hints hints={drill.hints} total={drill.hintsTotal} onMore={() => void act("hint").then(load)} note="Using a hint is recorded with your result." />
              {!result?.passed && <Button tone="secondary" onClick={() => void compare()}>Show one way to do it</Button>}
            </div>
          </div>
        </main>
        <div className="case-tabs" role="group" aria-label="Show">
          <button type="button" aria-pressed={side === "files"} onClick={() => setSide("files")}>Files</button>
          <button type="button" aria-pressed={side === "task"} onClick={() => setSide("task")}>Task</button>
        </div>
      </div>
      {dialog}
    </>
  );
}

function Cases({ cases }: { cases: DrillCase[] }) {
  return (
    <ul className="marked">
      {cases.map((one) => (
        <li key={one.title} className={one.status === "passed" ? undefined : "is-failed"}>
          <strong>{one.status === "passed" ? "Passed" : one.status === "not run" ? "Not run" : "Failed"}:</strong> <Text>{one.title}</Text>
          {/* Output of the learner's program: shown as text, never as markup. */}
          {one.message && <pre tabIndex={0}>{one.message}</pre>}
        </li>
      ))}
    </ul>
  );
}

/** What a check found, in the words of `refault drill check`. */
function Results({ drill, result, head }: { drill: DrillView; result: DrillChecked; head: React.Ref<HTMLHeadingElement> }) {
  const t = result.testing;
  const caught = t?.broken.filter((one) => one.caught).length ?? 0;
  const tried = t && !result.build && !t.none && t.unstable.length === 0 && t.rejected.length === 0 && !result.limit;
  const passed = result.cases.filter((one) => one.status === "passed").length;
  const title = result.passed && !t
    ? "Passed"
    : result.build
      ? t ? "Your tests do not build" : "Your program does not build"
      : !t
        ? `${passed} of ${result.cases.length} cases passed`
        : t.none
          ? "There is nothing to mark"
          : t.unstable.length > 0
            ? "Your tests give different results on the same code"
            : t.rejected.length > 0
              ? "Your tests reject a version that follows the description"
              : tried ? `Your tests caught ${caught} of ${t.broken.length} broken versions` : "The check stopped early";

  return (
    <section className="checked" aria-labelledby="checked-name">
      <h2 id="checked-name" ref={head} tabIndex={-1}>{title}</h2>
      {result.passed && drill.outcome && <p>Result: <strong>{drill.outcome}</strong></p>}
      {t && t.changed.length > 0 && <p>You changed {t.changed.join(", ")}. A check uses its own copy of the program, so the change had no effect.</p>}
      {result.build && (
        <>
          {t && !t.own && <p>They do not build against a version that follows the description.</p>}
          <pre tabIndex={0}>{result.build}</pre>
        </>
      )}
      {result.limit && <p>{result.limit}</p>}
      {t?.none && <p>{t.none}</p>}
      {t && t.unstable.length > 0 && <ul className="marked">{t.unstable.map((name) => <li key={name} className="is-failed">{name}</li>)}</ul>}
      {t && t.rejected.length > 0 && (
        <>
          <p>{t.own ? "It is the code in your folder." : "It is not the code in your folder, and it does what the description says."}</p>
          <Cases cases={t.rejected} />
        </>
      )}
      {tried && !result.build && (
        <>
          <p>{t.tests} {t.tests === 1 ? "test passes" : "tests pass"} the correct versions.</p>
          {!result.passed && (
            <>
              <p>Not caught, by the part of the description each one breaks:</p>
              <ul className="marked">{t.broken.filter((one) => !one.caught).map((one) => <li key={one.area} className="is-failed">{one.area}{one.note && ` (${one.note})`}</li>)}</ul>
            </>
          )}
        </>
      )}
      {!t && !result.build && [true, false].map((example) => {
        const group = result.cases.filter((one) => one.example === example);
        return group.length > 0 && (
          <div key={String(example)}>
            <h3>{example ? "Examples" : "More cases"}</h3>
            <Cases cases={group} />
          </div>
        );
      })}
    </section>
  );
}

function Comparison({ drill, comparison, onBack }: { drill: DrillView; comparison: DrillComparison; onBack: () => void }) {
  const title = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    title.current?.focus();
    window.scrollTo(0, 0);
  }, []);
  const yours = drill.kind === "testing" ? "tests" : "code";
  return (
    <main id="main" tabIndex={-1} className="wrap compare">
      <header className="compare-head">
        <h2 ref={title} tabIndex={-1}>{comparison.passed ? `Your ${yours} passed. Compare.` : "Compare your files"}</h2>
        <Button tone="secondary" onClick={onBack}>Back to the drill</Button>
      </header>
      {comparison.broken.map((one) => (
        <section key={`${one.area} ${one.file}`}>
          <h2>Broken: {one.area}</h2>
          <p><Text>{one.why}</Text></p>
          <Sides label={`${one.file}, correct beside broken: ${one.area}`} before={one.correct} after={one.broken} names={{ left: "Correct", right: "Broken" }} context={4} />
        </section>
      ))}
      <p className="muted">This is one way to do it. Others can be just as good.</p>
      {comparison.files.map((file) => (
        <section key={file.name}>
          <h2><code>{file.name}</code></h2>
          <p><Text>{file.why}</Text></p>
          {file.missing && <p><strong>You do not have this file.</strong></p>}
          <Sides label={`Your ${file.name} beside the reference`} before={file.yours} after={file.reference} names={YOURS} />
        </section>
      ))}
    </main>
  );
}
