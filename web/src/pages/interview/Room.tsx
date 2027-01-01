import { useEffect, useRef, useState } from "react";
import { reviewsWritten, systemsWritten } from "virtual:interview";
import * as rules from "../../interview/rules";
import type { Interview, Rating } from "../../interview/rules";
import { store } from "../../practiceData";
import { Button } from "../../ui/Button";
import { Choices } from "../../ui/Choices";
import { Field } from "../../ui/Field";
import { Panel } from "../../ui/Panel";

/** The written examples of this interview, fetched when the first is needed. */
export function useWritten(interview: Interview, wanted: boolean) {
  const [written, setWritten] = useState<Record<string, rules.Written>>();
  const [failed, setFailed] = useState(false);
  const load = interview.round === "systems" ? systemsWritten[interview.level] : reviewsWritten[`${interview.lab}/${interview.level}`];
  useEffect(() => {
    if (!wanted || written) return;
    if (!load) return setWritten({}); // The questions have changed since.
    load().then((found) => setWritten(found.default), () => setFailed(true));
  }, [wanted, written, load]);
  return { written, failed };
}

/** Applies a rule to the stored interview. */
const act = (id: number, rule: (interview: Interview, now: number) => unknown) =>
  store.update((data) => {
    const interview = data.interviews.find((one) => one.id === id);
    if (interview) rule(interview, Date.now());
  });

function useNow(running: boolean) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!running) return;
    setNow(Date.now());
    const timer = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(timer);
  }, [running]);
  return now;
}

export function Room({ interview }: { interview: Interview }) {
  const { id } = interview;
  const now = useNow(interview.clock.running);
  const clock = rules.tick(interview.clock, now);
  const over = rules.isOver(clock);
  const paused = !clock.running;
  const left = rules.timeLeft(clock);
  const question = rules.current(interview);
  const entry = question ? rules.entryOf(interview, question.id) : undefined;
  // Once the time is over, the question being written can be finished. The next
  // one waits until the learner has chosen.
  const held = over && entry?.stage === "notes" && entry.text.trim() === "";
  const [finishing, setFinishing] = useState(false);
  const title = useRef<HTMLHeadingElement>(null);
  const round = rules.findRound(interview.round)!;
  const name = `${rules.findLevel(interview.level)?.name}, ${round.name.toLowerCase()}`;

  // A new question takes the focus, so that a screen reader says it.
  const first = useRef(true);
  useEffect(() => {
    if (first.current) first.current = false;
    else title.current?.focus();
  }, [interview.next]);

  const finish = () => {
    act(id, rules.finish);
    window.location.hash = `report=${id}`;
  };

  return (
    <div className="room">
      <div className="room-head">
        <div className="wrap room-bar">
          <a className="room-back" href="/#labs">Labs</a>
          <h1>{name}</h1>
          {clock.untimed ? (
            <p className="room-clock"><span className="room-time">{rules.clockText(clock.used)}</span> used, without the clock</p>
          ) : (
            <div className="room-clock">
              <div role="progressbar" aria-label="Time used" aria-valuemin={0} aria-valuemax={round.minutes} aria-valuenow={Math.floor(clock.used / 60_000)} className="bar-track">
                <div style={{ width: `${(100 * clock.used) / clock.limit}%` }} />
              </div>
              <p><span className="room-time">{rules.clockText(left)}</span> {paused ? "left, paused" : "left"}</p>
            </div>
          )}
          <p className="visually-hidden" role="status">{over ? "" : left <= 60_000 && !clock.untimed ? "One minute left." : left <= 300_000 && !clock.untimed ? "Five minutes left." : ""}</p>
          <div className="room-buttons">
            {paused
              ? <Button onClick={() => act(id, (one, at) => rules.resume(one, at, false))} disabled={over}>Resume</Button>
              : <Button tone="secondary" onClick={() => act(id, rules.pause)} disabled={over}>Pause</Button>}
            <Button tone="secondary" onClick={() => (question && !over ? setFinishing(true) : finish())}>Finish and review</Button>
          </div>
        </div>
      </div>

      {finishing && !over && (
        <div className="wrap">
          <div className="notice" role="alert">
            <p>Finish now? {interview.questions.length - interview.next} of {interview.questions.length} questions are not done. You cannot come back to them. Your notes are kept.</p>
            <Button onClick={finish}>Finish</Button>
            <Button tone="secondary" onClick={() => setFinishing(false)}>Keep going</Button>
          </div>
        </div>
      )}
      {over && (
        <div className="wrap">
          <div className="notice" role="alert">
            <p><strong>The time is over.</strong> Your notes are kept. Finish now, or carry on without the clock.</p>
            <Button onClick={finish}>Finish and review</Button>
            <Button tone="secondary" onClick={() => act(id, (one, at) => rules.resume(one, at, true))}>Continue without the clock</Button>
          </div>
        </div>
      )}

      <div className={`wrap room-body${interview.next === 0 ? " starting" : ""}`}>
        <section className="room-work" aria-label="Question">
          {!question ? (
            <>
              <h2 ref={title} tabIndex={-1}>That was the last question</h2>
              <p>Finish to see your report.</p>
              <Button onClick={finish}>Finish and review</Button>
            </>
          ) : held ? null : (
            <>
              <p className="muted">Question {interview.next + 1} of {interview.questions.length}</p>
              <div className="asks">
                <h2 ref={title} tabIndex={-1}>The interviewer asks</h2>
                <p>{question.prompt}</p>
              </div>
              <Stage key={question.id} interview={interview} question={question} paused={paused && !over} />
            </>
          )}
        </section>

        <Panel tone="graphite" className="room-task">
          <h2>The interviewer says</h2>
          <p>{interview.opening}</p>
          {interview.numbers.length > 0 && (
            <>
              <h3>Numbers to reason with</h3>
              <p className="muted">Invented for this exercise.</p>
              <ul>{interview.numbers.map((number) => <li key={number}>{number}</li>)}</ul>
            </>
          )}
          <p className="muted">Nothing runs in this round. Talk it through, and draw if it helps.</p>
        </Panel>
      </div>
    </div>
  );
}

function Stage({ interview, question, paused }: { interview: Interview; question: rules.Question; paused: boolean }) {
  const { id } = interview;
  const entry = rules.entryOf(interview, question.id);
  const [rating, setRating] = useState<Rating | "">("");
  const { written, failed } = useWritten(interview, entry.stage === "rate");
  const examples = written?.[question.id];

  const type = (text: string, followUps: string[]) => act(id, (one, at) => rules.write(one, at, text, followUps));
  const notes = (
    <Field label="Your answer" note="Say it out loud first, then note the main points here.">
      {(props) => <textarea {...props} rows={7} value={entry.text} disabled={paused} onChange={(event) => type(event.target.value, entry.followUps)} />}
    </Field>
  );

  if (entry.stage === "notes") {
    return (
      <>
        {notes}
        <div className="buttons">
          <Button onClick={() => act(id, rules.answer)} disabled={paused || entry.text.trim() === ""}>Done answering</Button>
          <Button tone="secondary" onClick={() => act(id, rules.skip)} disabled={paused}>Skip</Button>
        </div>
      </>
    );
  }
  if (entry.stage === "follow") {
    return (
      <>
        {notes}
        {question.followUps.map((asked, i) => (
          <Field key={asked} label={`Follow-up: ${asked}`}>
            {(props) => (
              <textarea {...props} rows={3} value={entry.followUps[i] ?? ""} disabled={paused}
                onChange={(event) => type(entry.text, question.followUps.map((_, j) => (j === i ? event.target.value : entry.followUps[j] ?? "")))} />
            )}
          </Field>
        ))}
        <div className="buttons">
          <Button onClick={() => act(id, rules.showExamples)} disabled={paused}>Show the examples</Button>
        </div>
      </>
    );
  }
  return (
    <>
      {entry.text.trim() !== "" && (
        <div className="your-notes">
          <h3>You noted</h3>
          <p>{entry.text}</p>
          {entry.followUps.filter((text) => text.trim()).map((text, i) => <p key={i}>{text}</p>)}
        </div>
      )}
      {failed ? (
        <p role="alert">The examples could not be loaded. Reload the page and try again.</p>
      ) : !written ? (
        <p role="status">Loading the examples.</p>
      ) : examples ? (
        <div className="examples">
          <h3>What a listener would hear</h3>
          <dl>
            <dt>Not yet</dt><dd>{examples.examples.notYet}</dd>
            <dt>Good</dt><dd>{examples.examples.good}</dd>
            <dt>Strong</dt><dd>{examples.examples.strong}</dd>
            {examples.alsoAccept && <><dt>Also as good</dt><dd>{examples.alsoAccept.join(" ")}</dd></>}
          </dl>
          {examples.source && <p>Read more: <a href={examples.source.url}>{examples.source.name}</a></p>}
        </div>
      ) : (
        <p>The examples for this question are no longer on the site.</p>
      )}
      {entry.skipped ? (
        <p>You skipped this one, so there is nothing to rate.</p>
      ) : (
        <Choices legend="How was yours?" name={`rating-${question.id}`} value={rating} onChange={(value) => setRating(value as Rating | "")} disabled={paused}
          options={[...rules.RATINGS.map((one) => ({ value: one, label: one === "not yet" ? "Not yet" : one === "good" ? "Good" : "Strong" })), { value: "", label: "Leave it unrated" }]} />
      )}
      <div className="buttons">
        <Button onClick={() => act(id, (one, at) => rules.rate(one, at, rating))} disabled={paused}>
          {interview.next + 1 < interview.questions.length ? "Next question" : "Done with the last question"}
        </Button>
      </div>
    </>
  );
}
