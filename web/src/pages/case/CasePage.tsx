import { marked } from "marked";
import { useEffect, useState, type ReactNode } from "react";
import cases from "virtual:cases";
import type { Case } from "../../case/content";
import { newProgress } from "../../case/rules";
import { briefFor, type Lab } from "../../labs";
import { store, usePracticeData } from "../../practiceData";
import { TextLink } from "../../ui/TextLink";
import { PracticeData } from "../PracticeData";
import "../practice.css";
import "./case.css";
import { Investigated, Reference } from "./Ending";
import { Evidence, recordedOn } from "./Evidence";
import { Hints } from "./Hints";
import { Predict } from "./Predict";
import { ChoiceQuestion, ValueQuestion, type Edit } from "./Questions";
import { FAILED, useLoaded } from "./useLoaded";

export default function CasePage({ lab }: { lab: Lab }) {
  const [data, failed] = useLoaded(cases[lab.id]);
  const [round, setRound] = useState(0); // A new round forgets what was typed.
  useEffect(() => {
    document.title = `Investigate: ${lab.title} | Refault`;
  }, [lab]);

  return (
    <article>
      <header className="wrap lab-head">
        <h1>Investigate: {lab.title}</h1>
        <p className="lead">Read what the broken system showed, work out the cause, and say what would have warned you. Nothing to install.</p>
        <p><TextLink href={`/labs/${lab.id}`}>Back to the lab page</TextLink></p>
      </header>
      {failed && <p className="wrap" role="alert">{FAILED}</p>}
      {data ? <Investigation key={round} lab={lab} data={data} onRestart={() => {
        store.update((saved) => void delete saved.cases[lab.id]);
        setRound(round + 1);
        window.scrollTo(0, 0);
      }} /> : !failed && <p className="wrap">Loading.</p>}
    </article>
  );
}

function Step({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section className="case-step" aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{title}</h2>
      {children}
    </section>
  );
}

function Investigation({ lab, data, onRestart }: { lab: Lab; data: Case; onRestart: () => void }) {
  const progress = usePracticeData().cases[lab.id] ?? newProgress();
  const edit: Edit = (change) =>
    store.update((saved) => {
      const own = saved.cases[lab.id] ?? newProgress();
      change(own);
      saved.cases[lab.id] = own;
    });
  const open = (id: string) => {
    if (!progress.opened.includes(id)) edit((draft) => void (draft.opened.includes(id) || draft.opened.push(id)));
  };
  const of = (stage: string) => data.questions.filter((question) => question.stage === stage);
  const props = { data, progress, edit };

  return (
    <>
      <div className="wrap case">
        <Step id="brief" title="1. The brief">
          {/* The brief is Markdown from this repository, not user input. */}
          <div className="prose" dangerouslySetInnerHTML={{ __html: marked.parse(briefFor(lab.id).replace(/^##/gm, "###"), { async: false }) }} />
        </Step>
        <Step id="evidence" title="2. Look at the evidence">
          <p className="muted">Recorded from the running lab on {recordedOn(data.recordedAt)}, and from its files. Open what you would look at. Not all of it helps.</p>
          <Evidence data={data} progress={progress} onOpen={open} />
        </Step>
        <Step id="found" title="3. What did you find?">
          {of("evidence").map((question) => <ValueQuestion key={question.id} question={question} {...props} />)}
        </Step>
        <Step id="predict" title="4. Predict the cause">
          <Predict progress={progress} edit={edit} />
        </Step>
        <Step id="cause" title="5. The cause">
          {of("cause").map((question) => <ChoiceQuestion key={question.id} question={question} {...props} />)}
          <Hints data={data} progress={progress} edit={edit} />
        </Step>
        <Step id="prevention" title="6. Prevention">
          {of("prevention").map((question) => <ChoiceQuestion key={question.id} question={question} {...props} />)}
        </Step>
        <Step id="reference" title="7. Post-mortem and reference fix">
          <Reference data={data} progress={progress} edit={edit} />
        </Step>
      </div>
      <Investigated lab={lab} data={data} progress={progress} onRestart={onRestart} />
      <section className="wrap saved" aria-labelledby="saved-title">
        <h2 id="saved-title">Your practice data</h2>
        <PracticeData />
      </section>
    </>
  );
}
