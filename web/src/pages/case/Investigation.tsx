import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { choices } from "virtual:case";
import type { Choices as ChoiceContent, Evidence } from "../../case/content";
import * as rules from "../../case/rules";
import type { Progress } from "../../case/rules";
import type { Lab } from "../../labs";
import { StepNav } from "../../case/header";
import { LabHeader } from "./CaseHeader";
import { useLoaded } from "./CasePage";
import { Desk } from "./Desk";
import { Questions, type Act } from "./Questions";
import { Review } from "./Review";

const STEPS = ["Evidence", "Prediction", "Cause", "Prevention"];

export type View = number | "review";
type Side = "evidence" | "questions";

/** What there is to look at beside what the learner makes of it, and then the review. */
export function Investigation({ lab, evidence, progress, act }: { lab: Lab; evidence: Evidence; progress: Progress; act: Act }) {
  const done = rules.steps(progress, lab.asks);
  const all = done.every(Boolean);
  const unlocked = rules.unlocked(progress);
  const { value: more, failed } = useLoaded<ChoiceContent>(choices[lab.id], unlocked);
  const [cause, prevention] = [lab.asks.cause, lab.asks.prevention].map((id) => more?.questions.find((one) => one.id === id));

  // A case opens at its first unfinished step, and a finished one at its review.
  const [view, setView] = useState<View>(() => (all ? "review" : done.indexOf(false) + 1));
  const found = evidence.questions.filter((one) => rules.settled(progress, one.id)).length;

  useEffect(() => {
    if (all && progress.done === undefined) act((one) => (one.done = Date.now()));
  }, [all]);

  // On a phone one side shows at a time, and each keeps its place.
  const [side, setSide] = useState<Side>(() => (found > 0 || unlocked ? "questions" : "evidence"));
  const places = useRef<Record<Side, number>>({ evidence: 0, questions: 0 });
  const turn = (next: Side) => {
    places.current[side] = window.scrollY;
    setSide(next);
  };
  useLayoutEffect(() => {
    window.scrollTo(0, places.current[side]); // Returns a promise in Chrome, so not from the effect.
  }, [side]);

  const go = (next: View) => {
    setView(next);
    setSide("questions");
    if (next === "review" || view === "review") window.scrollTo(0, 0);
  };
  const again = () => {
    act((one) => Object.assign(one, { ...rules.begin(), sure: undefined, notes: one.notes, done: one.done }));
    go(1);
  };

  const outcome = cause && prevention && all ? rules.outcome(progress, [...evidence.questions.map((one) => one.id), cause.id, prevention.id]) : undefined;
  const reviewing = view === "review" && all;
  const step = view === "review" ? done.indexOf(false) + 1 || 4 : view;

  return (
    <div className={reviewing ? "case is-review" : `case shows-${side}`}>
      <LabHeader lab={lab}>
        <StepNav names={STEPS} view={reviewing ? "review" : step} done={done} reachable={[true, true, unlocked, done[2]]} onChoose={go} />
      </LabHeader>
      {reviewing ? (
        outcome
          ? <Review lab={lab} progress={progress} outcome={outcome} cause={cause!} prevention={prevention!} act={act} onAgain={again} />
          : <p className="case-said" role={failed ? "alert" : "status"}>{failed ? "The review could not be loaded. Reload the page and try again." : "Loading the review."}</p>
      ) : (
        <>
          <div className="case-main">
            <Desk lab={lab} evidence={evidence} seen={progress.seen} onOpen={(id) => progress.seen.includes(id) || act((one) => one.seen.push(id))} />
            <Questions lab={lab} evidence={evidence} progress={progress} act={act} view={step} go={go} done={done} more={more} failed={failed} />
          </div>
          <div className="case-tabs" role="group" aria-label="Show">
            <button type="button" aria-pressed={side === "evidence"} onClick={() => turn("evidence")}>Evidence</button>
            <button type="button" aria-pressed={side === "questions"} onClick={() => turn("questions")}>
              Questions{step === 1 && <span> {found} of {evidence.questions.length}</span>}
            </button>
          </div>
        </>
      )}
    </div>
  );
}
