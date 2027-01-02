import { useCallback, useEffect, useState } from "react";
import { get, post, Refused, why, type Job, type Problem, type State } from "./api";
import { Confirm, ProblemNote } from "./bits";
import { DrillPage, Drills } from "./Drills";
import { Labs } from "./Labs";
import { Room } from "./Room";

export function App() {
  const [state, setState] = useState<State>();
  const [job, setJob] = useState<Job | null>(null);
  const [docker, setDocker] = useState<Problem | null>(null);
  const [error, setError] = useState("");
  const [page, setPage] = useState(location.hash);
  const [consent, setConsent] = useState<{ id: string; text: string }>();
  // Counts the times the lab may have changed behind the page's back.
  const [tick, setTick] = useState(0);

  const refresh = useCallback(async () => {
    try {
      const found = await get<State>("/api/state");
      setState(found);
      setJob(found.job);
      setError("");
    } catch (caught) {
      setError(why(caught));
    }
    setTick((before) => before + 1);
  }, []);
  const lookAtDocker = useCallback(async () => {
    await get<{ problem: Problem | null }>("/api/docker").then((found) => setDocker(found.problem), () => {});
  }, []);

  useEffect(() => {
    void refresh();
    void lookAtDocker();
    const moved = () => setPage(location.hash);
    const back = () => void refresh(); // A command in a terminal may have changed something.
    window.addEventListener("hashchange", moved);
    window.addEventListener("focus", back);
    return () => {
      window.removeEventListener("hashchange", moved);
      window.removeEventListener("focus", back);
    };
  }, [refresh, lookAtDocker]);

  // Follow a running action until it ends.
  useEffect(() => {
    if (!job?.running) return;
    const next = setTimeout(async () => {
      try {
        const found = (await get<{ job: Job }>("/api/job")).job;
        setJob(found);
        if (found.running) return;
        await refresh();
        if (found.error) void lookAtDocker();
        else setDocker(null);
      } catch (caught) {
        setError(why(caught));
        setJob((before) => before && { ...before }); // Try again.
      }
    }, 600);
    return () => clearTimeout(next);
  }, [job, refresh, lookAtDocker]);

  const start = async (id: string, agree = false) => {
    setConsent(undefined);
    setError("");
    try {
      setJob((await post<{ job: Job }>("/api/start", { lab: id, agree })).job);
    } catch (caught) {
      if (caught instanceof Refused && caught.body.consent) setConsent({ id, text: caught.body.consent });
      else setError(why(caught));
    }
  };

  // A start from the list opens the lab once it has worked.
  const [opening, setOpening] = useState("");
  const startAndOpen = (id: string) => {
    setOpening(id);
    void start(id);
  };
  useEffect(() => {
    if (opening && job && job.lab === opening && job.kind === "start" && !job.running && !job.error) {
      setOpening("");
      location.hash = "";
    }
  }, [job, opening]);

  const drills = page.startsWith("#drills");
  const drill = page.startsWith("#drills/") ? page.slice("#drills/".length) : "";
  const room = state?.active && page !== "#labs" && !drills;

  return (
    <>
      <a className="skip" href="#main" onClick={(event) => { event.preventDefault(); document.getElementById("main")?.focus(); }}>Skip to the content</a>
      {(error || docker) && (
        <div className="notices">
          {error && <p className="problem" role="alert">{error}</p>}
          {docker && <ProblemNote problem={docker} />}
        </div>
      )}
      {!state ? (
        <main id="main" tabIndex={-1} className="wrap">{!error && <p role="status">Loading.</p>}</main>
      ) : drill ? (
        <DrillPage key={drill} id={drill} job={job} tick={tick} onJob={setJob} />
      ) : drills ? (
        <Drills tick={tick} />
      ) : room ? (
        <Room key={state.active} id={state.active} job={job} tick={tick} onJob={setJob} onStart={start} />
      ) : (
        <Labs labs={state.labs} active={state.active} job={job} onStart={startAndOpen} />
      )}
      {consent && <Confirm text={consent.text} yes="I agree, start it" onYes={() => void start(consent.id, true)} onNo={() => { setConsent(undefined); setOpening(""); }} />}
    </>
  );
}
