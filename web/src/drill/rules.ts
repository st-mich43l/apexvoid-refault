// What a learner does with an architecture drill, and how the result is recorded.
// internal/drill and internal/practice are the reference, and both are tested
// against internal/drill/testdata/web.json.

import { cost, evaluate, passed, without, type Design, type Outcome as Scenario } from "./model.ts";

export type Choice = { id: string; because: string };
export type Result = "solved" | "solved with hints" | "solved after seeing the answer";
export type DrillProgress = { choices: Choice[]; hintsUsed: number; sawSolution?: boolean; outcome?: Result; at?: number };

export const begin = (): DrillProgress => ({ choices: [], hintsUsed: 0 });

/** Whether saved data can be used as the progress of a drill. */
export function isDrillProgress(value: unknown): value is DrillProgress {
  const one = value as DrillProgress;
  return typeof one === "object" && one !== null && typeof one.hintsUsed === "number" && Array.isArray(one.choices) &&
    one.choices.every((c) => typeof c?.id === "string" && typeof c.because === "string");
}

/** The ids of the changes made. One that the design no longer has is left out. */
export const chosen = (design: Design, progress: DrillProgress) =>
  progress.choices.map((choice) => choice.id).filter((id) => design.changes.some((change) => change.id === id));

/** The changes that have to be made before this one. */
export function needs(design: Design, made: string[], id: string): string[] {
  return (design.changes.find((change) => change.id === id)?.needs ?? []).filter((need) => !made.includes(need));
}

export function choose(design: Design, progress: DrillProgress, id: string): boolean {
  const made = chosen(design, progress);
  if (!design.changes.some((change) => change.id === id) || made.includes(id) || needs(design, made, id).length > 0) return false;
  progress.choices.push({ id, because: "" });
  return true;
}

/** Takes a change back, and with it those that need it. */
export function undo(design: Design, progress: DrillProgress, id: string) {
  const left = without(design, chosen(design, progress), id);
  progress.choices = progress.choices.filter((choice) => left.includes(choice.id));
}

/** The learner's sentence on what a change gives up. It is kept and shown, never marked. */
export function explain(progress: DrillProgress, id: string, because: string) {
  const choice = progress.choices.find((one) => one.id === id);
  if (choice) choice.because = because;
}

/** The changes made without a sentence yet. A design is not checked with any. */
export const unexplained = (design: Design, progress: DrillProgress) =>
  chosen(design, progress).filter((id) => !progress.choices.find((one) => one.id === id)!.because.trim());

export type Judged = { spent: number; budget: number; scenarios: Scenario[]; passed: boolean };

/** Works out every scenario for the design with the chosen changes. */
export function judge(design: Design, made: string[]): Judged {
  const spent = cost(design, made);
  const scenarios = design.scenarios.map((scenario) => evaluate(design, made, scenario));
  return { spent, budget: design.budget, scenarios, passed: spent <= design.budget && scenarios.every(passed) };
}

/** False when every hint has been shown. */
export function hint(progress: DrillProgress, count: number): boolean {
  if (progress.hintsUsed >= count) return false;
  progress.hintsUsed++;
  return true;
}

export function showSolution(progress: DrillProgress) {
  progress.sawSolution = true;
}

/** Stores the first pass and how it was reached. Later passes and later help change nothing. */
export function recordPass(progress: DrillProgress) {
  if (progress.outcome) return;
  progress.outcome = progress.sawSolution ? "solved after seeing the answer" : progress.hintsUsed > 0 ? "solved with hints" : "solved";
}
