import { useState } from "react";
import { steps } from "../case/rules";
import type { Progress } from "../case/rules";
import { findLab, labs, TRACKS, trackName, type Lab } from "../labs";
import { usePracticeData } from "../practiceData";
import { Button } from "../ui/Button";
import { RuledList } from "../ui/RuledList";
import { Segmented } from "../ui/Segmented";
import { Instrument } from "./Instrument";
import "./home.css";

const FIRST = "backups-that-never-ran";

const GROUPS = [
  ["Entry", "Start here. One fault, clear evidence."],
  ["Mid", "The obvious fix does not hold."],
  ["Senior", "Several systems, and a choice to defend."],
] as const;

const FILTERS = [["all", "All"], ...TRACKS.map((track) => [track, trackName[track]] as const)] as const;

// The filter is part of the address, so that a filtered list can be shared.
const fromAddress = () => {
  const track = new URLSearchParams(window.location.search).get("track") ?? "";
  return TRACKS.includes(track) ? track : "all";
};

/** The step a case has reached, from 1 to 4, or undefined when all four are done. */
const stepNow = (lab: Lab, progress: Progress) => {
  const index = steps(progress, lab.asks).indexOf(false);
  return index < 0 ? undefined : index + 1;
};

/** The case worked on last, of those with a step left. */
function latest(cases: Record<string, Progress>) {
  let found: { lab: Lab; progress: Progress } | undefined;
  for (const [id, progress] of Object.entries(cases)) {
    const lab = findLab(id);
    if (lab?.investigate && stepNow(lab, progress) && (progress.at ?? 0) >= (found?.progress.at ?? 0)) found = { lab, progress };
  }
  return found;
}

export function Home() {
  const { cases } = usePracticeData();
  const [track, setTrack] = useState(fromAddress);
  const [filtered, setFiltered] = useState(false); // Nothing is announced before the learner filters.
  const shown = track === "all" ? labs : labs.filter((lab) => lab.track === track);

  const choose = (next: string) => {
    setTrack(next);
    setFiltered(true);
    window.history.replaceState(null, "", next === "all" ? "/#labs" : `/?track=${next}#labs`);
  };

  return (
    <>
      <section className="wrap hero">
        <h1><span>The log says completed.</span> <span>The file is empty.</span></h1>
        <div className="hero-sub">
          <p>Refault rebuilds real production outages. Investigate one here in your browser, fix it on your own machine, and be ready to explain it.</p>
          <Button href={`/labs/${FIRST}/investigate`}>Investigate this one</Button>
        </div>
        <Instrument />
      </section>

      <section className="wrap catalogue" id="labs">
        <header className="catalogue-head">
          <h2>{labs.length} outages to investigate</h2>
          <Segmented label="Filter by track" options={FILTERS} value={track} onChange={choose} />
        </header>
        <p className="visually-hidden" role="status">{filtered ? `${shown.length} ${shown.length === 1 ? "lab" : "labs"} shown` : ""}</p>
        <CarryOn found={latest(cases)} />
        {GROUPS.map(([level, about]) => {
          const rows = shown.filter((lab) => lab.level === level).sort((a, b) => a.minutes - b.minutes);
          if (rows.length === 0) return null;
          const done = rows.filter((lab) => cases[lab.id]?.done !== undefined).length;
          return (
            <section className="group" key={level} aria-labelledby={`level-${level}`}>
              <header>
                <h3 id={`level-${level}`}>{level}</h3>
                <p>{about}</p>
                <p className="group-count">{done} of {rows.length}<span className="visually-hidden"> investigated</span></p>
              </header>
              <RuledList items={rows} itemKey={(lab) => lab.id}>
                {(lab) => <Row lab={lab} progress={cases[lab.id]} />}
              </RuledList>
            </section>
          );
        })}
      </section>

      <section className="wrap next">
        <div>
          <h2>Then fix it for real</h2>
          <p>Run the same broken system with Docker, with a terminal and an editor in your browser. Its checks replay the failure against your repair.</p>
          <Button href="/install" tone="secondary">Set up your computer</Button>
        </div>
        <div>
          <h2>Then explain it</h2>
          <p>Systems questions and design reviews against a clock, at four levels. Nothing to install.</p>
          <Button href="/interview" tone="secondary">Practise an interview</Button>
        </div>
      </section>
    </>
  );
}

function Row({ lab, progress }: { lab: Lab; progress?: Progress }) {
  const done = progress?.done !== undefined;
  const step = progress && !done ? stepNow(lab, progress) : undefined;
  return (
    <a className="row" href={`/labs/${lab.id}`}>
      <span className="row-title">{lab.title}</span>
      <span className="row-summary">{lab.summary}</span>
      {done && <span className="row-state is-done">Investigated</span>}
      {step && <span className="row-state">Step {step} of 4</span>}
      <span className="row-track">{trackName[lab.track]}</span>
      <span className="row-time">{lab.minutes} min</span>
    </a>
  );
}

function CarryOn({ found }: { found?: { lab: Lab; progress: Progress } }) {
  if (!found) return null;
  const done = steps(found.progress, found.lab.asks);
  const now = done.indexOf(false);
  return (
    <a className="carry" href={`/labs/${found.lab.id}/investigate`}>
      <span className="carry-what">
        <span className="carry-lead">Carry on where you stopped</span> <strong>{found.lab.title}</strong>
      </span>
      <span className="carry-steps" aria-hidden="true">
        {done.map((one, index) => <i key={index} className={one ? "is-done" : index === now ? "is-now" : undefined} />)}
      </span>
      <span>Step {now + 1} of 4</span>
    </a>
  );
}
