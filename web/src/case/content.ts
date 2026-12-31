// The shape of one case, as web/case-content.ts writes it.
import type { Check, Option, Question } from "./rules";

type Loader<T> = () => Promise<{ default: T }>;

export type Item = { id: string; kind: "run" | "file"; name: string };
/** A recorded command has a command; a workspace file has only its text. */
export type Evidence = { output: string; command?: string; service?: string; leftOut?: number };
export type Solution = { postmortem: string; files: { file: string; why: string; diff: [string, string][] }[] };

export type Case = {
  recordedAt: string;
  items: Item[];
  questions: Question[];
  hintCount: number;
  item: Record<string, Loader<Evidence>>;
  check: Record<string, Loader<Check>>;
  options: Loader<Record<string, Option[]>>;
  hints: Loader<string[]>;
  solution: Loader<Solution>;
};
