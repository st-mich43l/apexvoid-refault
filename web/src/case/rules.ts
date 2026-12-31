// The rules of a lab, for the cases investigated on the website. Go is the
// reference: internal/practice/practice.go. Both are tested against
// internal/practice/testdata/web.json, so change them together.

export type Stage = "evidence" | "cause" | "prevention";
export type Question = { id: string; stage: Stage; type: "value" | "choice"; prompt: string };
export type Option = { id: string; text: string; correct?: boolean; feedback?: string };
/** What marking one question needs. It loads only when an answer is given. */
export type Check = { explanation: string; options?: Option[]; accept?: string[] };

export type Answer = { attempts: number; solved: boolean; revealed: boolean; value: string; first: string };
export type Progress = {
  prediction: string;
  confidence: string; // The website asks how sure the learner is. The command line does not.
  hintsUsed: number;
  solutionShown: boolean;
  answers: Record<string, Answer>;
  opened: string[]; // The evidence that was looked at.
};

export const newProgress = (): Progress => ({ prediction: "", confidence: "", hintsUsed: 0, solutionShown: false, answers: {}, opened: [] });

export type Mark = { correct: boolean; explanation: string; feedback: string };
export type ErrorName = "locked" | "needsPrediction" | "empty" | "notAnOption";

export class RuleError extends Error {
  code: ErrorName;
  constructor(code: ErrorName) {
    super(code);
    this.code = code;
  }
}

export const unlocked = (progress: Progress) => progress.prediction !== "";
export const locked = (progress: Progress, question: Question) => question.stage !== "evidence" && !unlocked(progress);

const NUMBER = /^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/;

/** Two values are compared as numbers when both are numbers. */
export function same(a: string, b: string): boolean {
  a = a.trim();
  b = b.trim();
  if (NUMBER.test(a) && NUMBER.test(b)) return Number(a) === Number(b);
  return a.toLowerCase() === b.toLowerCase();
}

const option = (check: Check, id: string) => check.options?.find((one) => one.id.toLowerCase() === id.toLowerCase());

const record = (progress: Progress, id: string): Answer =>
  (progress.answers[id] ??= { attempts: 0, solved: false, revealed: false, value: "", first: "" });

/** What one given value is worth. Nothing is recorded. */
export function mark(question: Question, check: Check, value: string): Mark {
  value = value.trim();
  let correct = false;
  let feedback = "";
  if (question.type === "choice") {
    const chosen = option(check, value);
    if (!chosen) throw new RuleError("notAnOption");
    correct = chosen.correct === true;
    feedback = chosen.feedback ?? "";
  } else {
    correct = (check.accept ?? []).some((want) => same(value, want));
  }
  return { correct, explanation: correct ? check.explanation : "", feedback: correct ? "" : feedback };
}

export function answer(progress: Progress, question: Question, check: Check, value: string): Mark {
  if (locked(progress, question)) throw new RuleError("locked");
  value = value.trim();
  if (value === "") throw new RuleError("empty");
  const result = mark(question, check, value);
  const saved = record(progress, question.id);
  if (!saved.solved) {
    saved.attempts++;
    saved.solved = result.correct;
    saved.value = value;
    saved.first ||= value;
  }
  return result;
}

/** The answer itself, for somebody who asks to see it. */
export function shown(question: Question, check: Check): string {
  if (question.type === "value") return (check.accept ?? []).join(" or ");
  return check.options?.find((one) => one.correct)?.text ?? "";
}

export function reveal(progress: Progress, question: Question, check: Check): string {
  if (locked(progress, question)) throw new RuleError("locked");
  const saved = record(progress, question.id);
  if (!saved.solved) saved.revealed = true;
  return shown(question, check);
}

export function predict(progress: Progress, text: string) {
  text = text.trim();
  if (text === "") throw new RuleError("empty");
  progress.prediction = text;
}

/** Counts one more hint and returns its number, or 0 when all have been shown. */
export function nextHint(progress: Progress, total: number): number {
  if (progress.prediction === "") throw new RuleError("needsPrediction");
  if (progress.hintsUsed >= total) return 0;
  return ++progress.hintsUsed;
}

export const settled = (progress: Progress, id: string) => Boolean(progress.answers[id]?.solved || progress.answers[id]?.revealed);

export const stageDone = (progress: Progress, questions: Question[], stage: Stage) => {
  const some = questions.filter((question) => question.stage === stage);
  return some.length > 0 && some.every((question) => settled(progress, question.id));
};

/** Every question answered or shown: the post-mortem may be opened. */
export const allSettled = (progress: Progress, questions: Question[]) => questions.every((question) => settled(progress, question.id));

/** Investigated is not fixed: the website cannot run the checks. */
export const investigated = (progress: Progress, questions: Question[]) =>
  unlocked(progress) && allSettled(progress, questions) && progress.solutionShown;
