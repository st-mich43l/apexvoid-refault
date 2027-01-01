import { useEffect, useState } from "react";
import { evidence } from "virtual:case";
import type { Evidence } from "../../case/content";
import * as rules from "../../case/rules";
import type { Progress } from "../../case/rules";
import type { Lab } from "../../labs";
import { store, usePracticeData } from "../../practiceData";
import { TextLink } from "../../ui/TextLink";
import { PracticeData } from "../PracticeData";
import "../practice.css";
import "./case.css";
import { Desk } from "./Desk";
import { Questions } from "./Questions";

/** Something that loads when it is first needed. */
export function useLoaded<T>(load: (() => Promise<{ default: T }>) | undefined, wanted: boolean) {
  const [value, setValue] = useState<T>();
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (!wanted || value !== undefined || !load) return;
    let current = true;
    load().then((found) => current && setValue(() => found.default), () => current && setFailed(true));
    return () => void (current = false);
  }, [load, wanted, value]);
  return { value, failed };
}

const nothing = rules.begin();

export default function CasePage({ lab }: { lab: Lab }) {
  const progress = usePracticeData().cases[lab.id] ?? nothing;
  const { value, failed } = useLoaded<Evidence>(evidence[lab.id], true);

  useEffect(() => {
    document.title = `Investigate: ${lab.title} | Refault`;
  }, [lab]);

  /** Applies a rule to the saved progress, and returns what the rule says. */
  const act = <T,>(rule: (progress: Progress) => T): T => {
    let result: T;
    store.update((data) => {
      const one = (data.cases[lab.id] ??= rules.begin());
      result = rule(one);
      one.at = Date.now(); // The home page carries on with the latest case.
    });
    return result!;
  };

  return (
    <article className="case">
      <header className="case-wrap case-head">
        <div>
          <h1>{lab.title}</h1>
          <p>{lab.summary}</p>
        </div>
        <TextLink href={`/labs/${lab.id}`}>About this lab</TextLink>
      </header>
      {failed ? (
        <p className="case-wrap" role="alert">The evidence could not be loaded. Reload the page and try again.</p>
      ) : !value ? (
        <p className="case-wrap" role="status">Loading the evidence.</p>
      ) : (
        <Questions lab={lab} evidence={value} progress={progress} act={act}>
          <Desk lab={lab} evidence={value} seen={progress.seen} onOpen={(id) => progress.seen.includes(id) || act((one) => one.seen.push(id))} />
        </Questions>
      )}
      <div className="case-wrap saved">
        <PracticeData />
      </div>
    </article>
  );
}
