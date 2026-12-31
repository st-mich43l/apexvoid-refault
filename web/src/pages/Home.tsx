import { INSTALL } from "../install";
import { labs, trackName } from "../labs";
import { usePracticeData } from "../practiceData";
import type { Progress } from "../case/rules";
import { Button } from "../ui/Button";
import { CommandBlock } from "../ui/CommandBlock";
import { Panel } from "../ui/Panel";
import { RuledList } from "../ui/RuledList";
import { Trace } from "./Trace";

const COUNTS = ["No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"];
const FIRST = "backups-that-never-ran";

const open = labs.filter((lab) => lab.investigate).length;
const investigated = (progress: Progress) => progress.done !== undefined;

export function Home() {
  const { cases } = usePracticeData();
  return (
    <>
      <section className="wrap hero">
        <div className="hero-top">
          <h1><span>The log says completed.</span> <span>The file is empty.</span></h1>
          <div className="hero-side">
            <p className="lead">Refault rebuilds real production outages. Investigate one here in your browser, fix it on your own machine, and be ready to explain it.</p>
            <Button href={`/labs/${FIRST}/investigate`}>Investigate this one</Button>
          </div>
        </div>
        <Trace />
      </section>

      <section className="wrap labs" id="labs">
        <div className="section-head">
          <h2>{COUNTS[labs.length] ?? labs.length} outages to fix</h2>
          <p>Each one follows a public post-mortem. You see what people noticed. The cause is yours to find{open === labs.length ? ", here in your browser" : ""}.</p>
        </div>
        <RuledList items={labs} itemKey={(lab) => lab.id}>
          {(lab) => (
            <a className="row" href={`/labs/${lab.id}`}>
              <span className="row-title">{lab.title}</span>
              <span className="row-summary">{lab.summary}</span>
              {cases[lab.id] && <span className="row-state">{investigated(cases[lab.id]) ? "Investigated" : "Started"}</span>}
              <span className="row-track">{trackName[lab.track]}</span>
              <span className="row-time">{lab.minutes} min</span>
            </a>
          )}
        </RuledList>
      </section>

      <section className="wrap interview-offer" aria-labelledby="interview-title">
        <div>
          <h2 id="interview-title">Practise the interview</h2>
          <p>Systems questions and design reviews against a clock, here in your browser. Nothing to install, and your answers stay with you.</p>
        </div>
        <Button href="/interview">Start practising</Button>
      </section>

      <section className="wrap run">
        <div className="run-text">
          <h2>Then fix it for real</h2>
          <p>Run the same broken system on your own machine, repair it, and let its checks replay the failure. You need Docker with Compose, and Go 1.24 or newer.</p>
        </div>
        <Panel tone="graphite" className="run-commands">
          <CommandBlock lines={[INSTALL, `refault start ${FIRST}`]} />
        </Panel>
      </section>
    </>
  );
}
