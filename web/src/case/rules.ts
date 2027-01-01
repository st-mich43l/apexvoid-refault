// The rules of investigating a case on the website: what is open, how an answer
// is marked and what counts as done. internal/practice is the reference, and
// both are tested against internal/practice/testdata/web.json.
//
// Nothing is fixed here, so a case is "investigated" and never "solved".

export type Stage = "evidence" | "cause" | "prevention";
export type Option = { id: string; text: string; correct?: boolean; feedback?: string };
export type Key = { id: string; stage: Stage; accept?: string[]; options?: Option[]; explanation: string };

export type Answer = { attempts: number; solved: boolean; revealed: boolean };
export type Sure = "guess" | "fairly" | "certain";
export type Progress = { answers: Record<string, Answer>; prediction: string; sure?: Sure; hintsUsed: number; notes: string; seen: string[]; done?: number; at?: number };

export const begin = (): Progress => ({ answers: {}, prediction: "", hintsUsed: 0, notes: "", seen: [] });

/** Before a prediction, reading the options would replace the learner's own guess. */
export const unlocked = (progress: Progress) => progress.prediction !== "";
const locked = (progress: Progress, key: Key) => key.stage !== "evidence" && !unlocked(progress);

const NUMBER = /^[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?$/i;

/** Two numbers are compared as numbers, anything else as text without regard to case. */
export function same(a: string, b: string): boolean {
  [a, b] = [a.trim(), b.trim()];
  return NUMBER.test(a) && NUMBER.test(b) ? Number(a) === Number(b) : a.toLowerCase() === b.toLowerCase();
}

export type Mark = { correct: boolean; explanation?: string; feedback?: string };

/** Marks one answer. For a choice the value is the option's id. Undefined when nothing can be marked. */
export function answer(progress: Progress, key: Key, value: string): Mark | undefined {
  value = value.trim();
  if (locked(progress, key) || value === "") return undefined;
  let correct: boolean, feedback: string | undefined;
  if (key.options) {
    const option = key.options.find((one) => one.id.toLowerCase() === value.toLowerCase());
    if (!option) return undefined;
    [correct, feedback] = [option.correct === true, option.feedback];
  } else {
    correct = (key.accept ?? []).some((want) => same(value, want));
  }
  const record = (progress.answers[key.id] ??= { attempts: 0, solved: false, revealed: false });
  if (!record.solved) {
    record.attempts++;
    record.solved = correct;
  }
  return correct ? { correct, explanation: key.explanation } : { correct, feedback };
}

/** Shows an answer and records it, unless the learner had already found it. */
export function reveal(progress: Progress, key: Key): string | undefined {
  if (locked(progress, key)) return undefined;
  const record = (progress.answers[key.id] ??= { attempts: 0, solved: false, revealed: false });
  if (!record.solved) record.revealed = true;
  return key.options ? key.options.find((one) => one.correct)!.text : (key.accept ?? []).join(" or ");
}

export function predict(progress: Progress, text: string): boolean {
  if (text.trim() === "") return false;
  progress.prediction = text.trim();
  return true;
}

/** Takes the next hint. False before a prediction, and when there are no more. */
export function hint(progress: Progress, total: number): boolean {
  if (!unlocked(progress) || progress.hintsUsed >= total) return false;
  progress.hintsUsed++;
  return true;
}

export const settled = (progress: Progress, id: string) => {
  const record = progress.answers[id];
  return record !== undefined && (record.solved || record.revealed);
};

/** What a case asks: how many questions about the evidence, and which are the other two. */
export type Asks = { evidence: number; cause: string; prevention: string };

/** Which of the four steps are done: evidence, prediction, cause, prevention. */
export function steps(progress: Progress, asks: Asks): boolean[] {
  const evidence = Object.keys(progress.answers).filter((id) => id !== asks.cause && id !== asks.prevention && settled(progress, id)).length;
  return [evidence >= asks.evidence, unlocked(progress), settled(progress, asks.cause), settled(progress, asks.prevention)];
}

export type Outcome = "investigated" | "investigated with hints" | "investigated after seeing an answer";

/** How the case was investigated, once every question is found or shown. */
export function outcome(progress: Progress, ids: string[]): Outcome | undefined {
  if (ids.length === 0 || !unlocked(progress) || !ids.every((id) => settled(progress, id))) return undefined;
  if (ids.some((id) => progress.answers[id].revealed)) return "investigated after seeing an answer";
  return progress.hintsUsed > 0 ? "investigated with hints" : "investigated";
}

const isObject = (value: unknown): value is Record<string, unknown> => typeof value === "object" && value !== null && !Array.isArray(value);

export const isProgress = (value: unknown): value is Progress =>
  isObject(value) && isObject(value.answers) && typeof value.prediction === "string" && typeof value.hintsUsed === "number" &&
  typeof value.notes === "string" && Array.isArray(value.seen) && value.seen.every((id) => typeof id === "string") &&
  Object.values(value.answers).every((one) => isObject(one) && typeof one.attempts === "number" && typeof one.solved === "boolean" && typeof one.revealed === "boolean");
