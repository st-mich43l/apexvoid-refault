import { marked } from "marked";
import { useEffect, useState } from "react";
import { briefFor, findLab, labs, planned, trackName, type Lab } from "./labs";

const REPO = "https://github.com/st-mich43l/apexvoid-refault";
const INSTALL = "go install github.com/st-mich43l/apexvoid-refault/cmd/refault@latest";

export function App() {
  const path = window.location.pathname.replace(/\/+$/, "") || "/";
  const lab = path.startsWith("/labs/") ? findLab(path.slice("/labs/".length)) : undefined;

  useEffect(() => {
    if (lab) document.title = `${lab.title} | Refault`;
  }, [lab]);

  return (
    <>
      <header className="bar">
        <a className="wordmark" href="/">Refault</a>
        <nav aria-label="Main">
          <a href="/#labs">Labs</a>
          <a href={REPO}>GitHub</a>
        </nav>
      </header>
      <main>{path === "/" ? <Home /> : lab ? <LabPage lab={lab} /> : <NotFound />}</main>
      <footer className="bar">
        <p>Labs are inspired by public post-mortems and are not endorsed by the companies involved.</p>
      </footer>
    </>
  );
}

function Home() {
  return (
    <>
      <section className="hero">
        <div>
          <h1>The log says completed. The file is empty.</h1>
          <p className="lead">
            Refault rebuilds real production outages as small systems you run on your own machine. Find the cause, fix it, then prove it cannot happen quietly again.
          </p>
          <a className="button" href={`/labs/${labs[0].id}`}>Open the first lab</a>
        </div>
        <Evidence />
      </section>

      <section className="split" id="start">
        <div>
          <h2>Run it locally</h2>
          <p>You need Docker with Compose, and Go 1.24 or newer to install the runner. Your work stays on your machine.</p>
        </div>
        <Commands lines={[INSTALL, "refault list", `refault start ${labs[0].id}`]} />
      </section>

      <section className="split">
        <div>
          <h2>How a lab works</h2>
          <p>You practise the whole incident, from the first alert to the check that would have caught it.</p>
        </div>
        <ol className="steps">
          <li><strong>Investigate.</strong> Answer questions about what the running system shows: its logs, files and shell.</li>
          <li><strong>Predict.</strong> Write down the cause in your own words, before you see any options.</li>
          <li><strong>Diagnose.</strong> Choose the cause. A wrong choice points you to evidence against it.</li>
          <li><strong>Fix.</strong> Edit the real files in your own editor. The checks replay the failure.</li>
          <li><strong>Prevent.</strong> Choose the signal that would have caught it.</li>
          <li><strong>Compare.</strong> See your files beside a reference fix, with the reason for each change.</li>
        </ol>
      </section>

      <section id="labs">
        <h2>Labs</h2>
        <ul className="labs">
          {labs.map((lab) => (
            <li key={lab.id} className="tag">
              <h3><a href={`/labs/${lab.id}`}>{lab.title}</a></h3>
              <p>{lab.summary}</p>
              <p className="facts">{trackName[lab.track]}, about {lab.minutes} minutes</p>
            </li>
          ))}
        </ul>
        {planned.length > 0 && (
          <>
            <h3 className="next">Planned</h3>
            <ul className="planned">
              {planned.map((lab) => (
                <li key={lab.title}>
                  <strong>{lab.title}</strong>
                  <span>{lab.summary}</span>
                  <span>{lab.track}</span>
                </li>
              ))}
            </ul>
          </>
        )}
      </section>
    </>
  );
}

function Evidence() {
  return (
    <figure className="evidence">
      <pre>{`$ refault logs backup
01:00:04 backup completed: orders-010004.dump
01:02:04 backup completed: orders-010204.dump
01:04:05 backup completed: orders-010405.dump

$ ls -l /backups
       `}<mark>0</mark>{`  01:00  orders-010004.dump
       `}<mark>0</mark>{`  01:02  orders-010204.dump
       `}<mark>0</mark>{`  01:04  orders-010405.dump`}</pre>
      <figcaption>Three backups from the first lab, shortened. The size of each one is 0 bytes.</figcaption>
    </figure>
  );
}

function LabPage({ lab }: { lab: Lab }) {
  return (
    <article>
      <div className="lab-head">
        <h1>{lab.title}</h1>
        <p className="lead">{lab.summary}</p>
      </div>
      <div className="lab-body">
        {/* The brief is Markdown from this repository, not user input. */}
        <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(briefFor(lab.id), { async: false }) }} />
        <aside>
          <h2>Start the lab</h2>
          <Commands lines={[INSTALL, `refault start ${lab.id}`]} />
          <h2>Work out the cause</h2>
          <Commands lines={["refault questions", 'refault predict "what you think is wrong"']} />
          <h2>When you are stuck</h2>
          <Commands lines={["refault hint"]} />
          <h2>Test your fix</h2>
          <Commands lines={["refault check"]} />
          <ul className="checks">
            {lab.checks.map((check) => <li key={check.id}>{check.title}</li>)}
          </ul>
          <h2>Compare</h2>
          <Commands lines={["refault solution"]} />
          <dl>
            <dt>Level</dt><dd>{lab.level}</dd>
            <dt>Time</dt><dd>About {lab.minutes} minutes</dd>
            <dt>You practise</dt><dd>{lab.skills.join(", ")}</dd>
          </dl>
          <details>
            <summary>Show the real outage (spoiler)</summary>
            <p><a href={lab.source.url}>{lab.source.name}</a></p>
          </details>
        </aside>
      </div>
    </article>
  );
}

function Commands({ lines }: { lines: string[] }) {
  return <div className="commands">{lines.map((line) => <Command key={line} text={line} />)}</div>;
}

function Command({ text }: { text: string }) {
  const [label, setLabel] = useState("Copy");
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setLabel("Copied");
    } catch {
      setLabel("Select it");
    }
    setTimeout(() => setLabel("Copy"), 1600);
  };
  return (
    <div className="command">
      <code tabIndex={0}>{text}</code>
      <button type="button" onClick={copy} aria-label={`Copy: ${text}`}>{label}</button>
    </div>
  );
}

function NotFound() {
  return (
    <section>
      <h1>There is no page here</h1>
      <p className="lead">The lab may have been renamed. <a href="/#labs">See all labs</a></p>
    </section>
  );
}
