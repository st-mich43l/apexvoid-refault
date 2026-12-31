import { INSTALL } from "../install";
import { labs, trackName } from "../labs";
import { Button } from "../ui/Button";
import { CommandBlock } from "../ui/CommandBlock";
import { Panel } from "../ui/Panel";
import { RuledList } from "../ui/RuledList";
import { Trace } from "./Trace";

const COUNTS = ["No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"];
const FIRST = "backups-that-never-ran";

export function Home() {
  return (
    <>
      <section className="wrap hero">
        <div className="hero-top">
          <h1><span>The log says completed.</span> <span>The file is empty.</span></h1>
          <div className="hero-side">
            <p className="lead">Refault rebuilds real production outages as systems you run on your own machine. Find the cause, fix it, and be ready to explain it.</p>
            <Button href="#labs">Choose a lab</Button>
          </div>
        </div>
        <Trace />
      </section>

      <section className="wrap labs" id="labs">
        <div className="section-head">
          <h2>{COUNTS[labs.length] ?? labs.length} outages to fix</h2>
          <p>Each one follows a public post-mortem. You see what people noticed. The cause is yours to find.</p>
        </div>
        <RuledList items={labs} itemKey={(lab) => lab.id}>
          {(lab) => (
            <a className="row" href={`/labs/${lab.id}`}>
              <span className="row-title">{lab.title}</span>
              <span className="row-summary">{lab.summary}</span>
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
          <h2>Runs on your machine</h2>
          <p>You need Docker with Compose, and Go 1.24 or newer. Your files and answers stay with you.</p>
        </div>
        <Panel tone="graphite" className="run-commands">
          <CommandBlock lines={[INSTALL, `refault start ${FIRST}`]} />
        </Panel>
      </section>
    </>
  );
}
