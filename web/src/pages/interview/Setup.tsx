import { useEffect, useRef, useState } from "react";
import { material, reviews, roles, systems } from "virtual:interview";
import { chooseLab, clockText, draw, findLevel, findRound, LEVELS, newInterview, ROUNDS, WEB_ROUNDS, type Interview, type Material } from "../../interview/rules";
import { findLab } from "../../labs";
import { store, usePracticeData } from "../../practiceData";
import { Button } from "../../ui/Button";
import { Choices } from "../../ui/Choices";
import { CommandBlock } from "../../ui/CommandBlock";
import { Field } from "../../ui/Field";
import { Panel } from "../../ui/Panel";
import { RuledList } from "../../ui/RuledList";
import { TextLink } from "../../ui/TextLink";
import { PracticeData } from "../PracticeData";

// From docs/design/interview-setup.html.
const SIGNALS: Record<string, string[]> = {
  entry: ["Looks at evidence before changing anything", "Says what they know, and what they are guessing", "Asks for help at the right moment"],
  mid: ["Tests one theory at a time, and drops it when the evidence disagrees", "Fixes the cause, then proves the fix", "Knows what the change could break"],
  senior: ["Limits the damage first, and explains the trade-off", "Finds why nobody was warned", "Keeps the whole team informed while working"],
  staff: ["Sees the pattern behind one failure", "Chooses a standard that teams will adopt, and says what it costs", "Decides what is not worth fixing"],
};

const WHY_COMPUTER: Record<string, string> = {
  troubleshooting: "You find and fix a system that is running. It runs in Docker on your computer.",
  "code-change": "You change code and prove the change with checks. The system runs in Docker on your computer.",
  "incident-story": "It is about a lab you have passed. Only your computer knows which those are.",
};

const pick = (n: number) => Math.floor(Math.random() * n);

export function Setup() {
  const { interviews } = usePracticeData();
  const [level, setLevel] = useState("mid");
  const [roleId, setRole] = useState("");
  const [roundId, setRound] = useState("systems");
  const [chosen, setChosen] = useState<string>(); // The lab of a design review, before it starts.
  const [problem, setProblem] = useState("");

  const role = roles.find((one) => one.id === roleId);
  const round = findRound(roundId)!;
  const offered = round.levels.includes(level);
  const inWeb = WEB_ROUNDS.includes(round.id);
  const onPath = (lab: string) => !role || role.labs.includes(lab);
  const candidates = Object.keys(reviews).filter((key) => key.endsWith(`/${level}`)).map((key) => key.split("/")[0]).filter(onPath);
  const pathHasRound = !role || role.labs.some((lab) => material[lab]?.[round.id]?.includes(level));
  const lab = chosen ? findLab(chosen) : undefined;
  const warning = useRef<HTMLHeadingElement>(null);

  // The warning takes the place of the button, so it takes the focus too.
  const warned = lab !== undefined;
  useEffect(() => {
    if (warned) warning.current?.focus();
  }, [warned]);

  const select = (set: (value: string) => void) => (value: string) => {
    setChosen(undefined);
    setProblem("");
    set(value);
  };

  function start(load: () => Promise<{ default: Material }>, about?: string) {
    load().then(({ default: found }) => {
      store.update((data) => {
        if (data.interviews.some((one) => !one.finished)) return; // Another tab started one.
        const asked = data.interviews.filter((one) => one.round === round.id).flatMap((one) => one.questions.map((q) => q.id));
        data.interviews.push(newInterview({
          id: Math.max(0, ...data.interviews.map((one) => one.id)) + 1,
          level, round, lab: about, role: role?.id, now: Date.now(),
          material: round.id === "systems" ? { ...found, questions: draw(found.questions, asked, pick) } : found,
        }));
      });
    }).catch(() => setProblem("The questions could not be loaded. Reload the page and try again."));
  }

  function chooseReview() {
    const before = interviews.filter((one) => one.round === "design-review" && one.lab).map((one) => one.lab!);
    setChosen(chooseLab(candidates, before, before.at(-1) ?? "", pick)?.lab);
  }

  const roundNote = (id: string) => `${findRound(id)!.what}${WEB_ROUNDS.includes(id) ? "" : ". Runs on your computer"}`;
  const command = `refault interview${role && pathHasRound ? ` --role ${role.id}` : ""} --level ${level} --round ${round.id}`;

  return (
    <>
      <section className="wrap setup-head">
        <h1>Practise the interview you are going to have</h1>
        <p className="lead">Choose your level and the round. You get a clock, and the questions an interviewer would ask next.</p>
      </section>

      <div className="wrap setup">
        <div className="setup-choices">
          <div>
            <Choices className="across" legend="Your level" name="level" value={level} onChange={select(setLevel)} options={LEVELS.map((one) => ({ value: one.id, label: one.name, note: one.who }))} />
            <p className="field-note">Years of experience are a guide, not a rule.</p>
          </div>
          <Field label="A role (optional)" note={role ? `${role.why} Rounds that matter most: ${role.rounds.map((id) => findRound(id)!.name.toLowerCase()).join(", ")}.` : "A role narrows the labs a round can be about."}>
            {(props) => (
              <select {...props} value={roleId} onChange={(event) => select(setRole)(event.target.value)}>
                <option value="">Any role</option>
                {roles.map((one) => <option key={one.id} value={one.id}>{one.name}</option>)}
              </select>
            )}
          </Field>
          <Choices className="rounds" legend="The round" name="round" value={roundId} onChange={select(setRound)} options={ROUNDS.map((one) => ({ value: one.id, label: one.name, note: roundNote(one.id), aside: `${one.minutes} min` }))} />
        </div>

        <Panel tone="graphite" className="setup-aside">
          <h2>{findLevel(level)!.name}, {round.name.toLowerCase()}</h2>
          <p className="muted">{round.minutes} minutes{inWeb ? "" : ", on your computer"}</p>

          {!offered ? (
            <p role="status">This round is not offered at {findLevel(level)!.name}. It is for: {round.levels.map((id) => findLevel(id)!.name).join(", ")}.</p>
          ) : lab ? (
            <div className="warning" role="group" aria-labelledby="warning-title">
              <h3 id="warning-title" ref={warning} tabIndex={-1}>This reveals what caused an outage</h3>
              <p>The task and the questions of this round say what went wrong in <strong>{lab.title}</strong>. {lab.summary}</p>
              <p>To work that out yourself first, choose another lab, or <a href={`/labs/${lab.id}`}>open this lab</a> before you come back.</p>
              <Button tone="signal" onClick={() => start(reviews[`${lab.id}/${level}`], lab.id)}>Start, and reveal it</Button>
              <Field label="Or choose another lab">
                {(props) => (
                  <select {...props} value={lab.id} onChange={(event) => setChosen(event.target.value)}>
                    {candidates.map((id) => <option key={id} value={id}>{findLab(id)?.title ?? id}</option>)}
                  </select>
                )}
              </Field>
              <Button tone="secondary" onClick={() => setChosen(undefined)}>Cancel</Button>
            </div>
          ) : (
            <>
              <h3>A strong answer at this level</h3>
              <ul className="signals">{SIGNALS[level].map((text) => <li key={text}>{text}</li>)}</ul>
              {!inWeb ? (
                <>
                  <p>{WHY_COMPUTER[round.id]}</p>
                  {!pathHasRound && <p>No lab on the {role!.name} path has this round, so the command leaves the role out.</p>}
                  <CommandBlock lines={[command]} />
                  <TextLink href="/install">Set up your computer</TextLink>
                </>
              ) : round.id === "systems" ? (
                <>
                  <div className="setup-go"><Button tone="signal" onClick={() => start(systems[level])}>Start the interview</Button></div>
                  {role && <p className="muted">Systems questions are not about a lab, so the role does not change them.</p>}
                </>
              ) : candidates.length > 0 ? (
                <div className="setup-go"><Button tone="signal" onClick={chooseReview}>Choose the lab</Button></div>
              ) : (
                <p role="status">No lab on the {role?.name} path has a design review at this level.</p>
              )}
            </>
          )}
          {problem && <p role="alert">{problem}</p>}
        </Panel>
      </div>

      <section className="wrap saved" aria-labelledby="saved-title">
        <h2 id="saved-title">Your practice data</h2>
        {interviews.length > 0 && <Earlier interviews={interviews} />}
        <PracticeData />
      </section>
    </>
  );
}

function Earlier({ interviews }: { interviews: Interview[] }) {
  return (
    <RuledList items={[...interviews].reverse()} itemKey={(one) => String(one.id)}>
      {(one) => (
        <p className="earlier">
          <span>
            {new Date(one.started).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" })}, {findLevel(one.level)?.name} {findRound(one.round)?.name.toLowerCase()}, {clockText(one.clock.used)} used
          </span>
          <TextLink href={`#report=${one.id}`}>Open the report</TextLink>
        </p>
      )}
    </RuledList>
  );
}
