import { useEffect, useState } from "react";
import { evidence } from "virtual:case";
import type { Evidence } from "../../case/content";
import * as rules from "../../case/rules";
import type { Progress } from "../../case/rules";
import type { Lab } from "../../labs";
import { store, usePracticeData } from "../../practiceData";
import "../practice.css";
import "./case.css";
import "../../case/workspace.css";
import "./page.css";
import { LabHeader } from "./CaseHeader";
import { Investigation } from "./Investigation";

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

  if (value) return <Investigation lab={lab} evidence={value} progress={progress} act={act} />;
  return (
    <div className="case">
      <LabHeader lab={lab} />
      {failed
        ? <p className="case-said" role="alert">The evidence could not be loaded. Reload the page and try again.</p>
        : <p className="case-said" role="status">Loading the evidence.</p>}
    </div>
  );
}
