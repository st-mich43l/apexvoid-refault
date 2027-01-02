// What the server of `refault ui` says. Marking happens there: nothing here holds
// an answer, a hint or a solution that the learner has not earned.

import type { Design } from "../../src/drill/model.ts";
import type { Choice } from "../../src/drill/rules.ts";

export type Summary = {
  id: string;
  title: string;
  summary: string;
  track: string;
  level: string;
  minutes: number;
  memory: number;
  elevated: boolean;
  progress: string;
  passed: boolean;
};
export type Problem = { kind: string; title: string; next: string };
export type Job = { id: number; kind: "start" | "stop" | "reset" | "check"; lab: string; drill?: string; running: boolean; output: string; error?: string; problem?: Problem };
export type State = { labs: Summary[]; active: string; job: Job | null };
export type Question = {
  id: string;
  stage: "evidence" | "cause" | "prevention";
  type: "value" | "choice";
  prompt: string;
  options?: { id: string; text: string }[];
  locked: boolean;
  solved: boolean;
  revealed: boolean;
  tried: boolean;
  answer?: string;
  explanation?: string;
};
export type Check = { id: string; title: string; passed: boolean; output?: string };
export type Lab = Summary & {
  brief: string;
  workspace: string;
  shell: string;
  services: string[];
  running: string[];
  checks: Check[];
  lastCheck: { results: Check[]; failed: number } | null;
  steps: { name: string; done: boolean; detail: string }[];
  prediction: string;
  questions: Question[];
  hints: string[];
  hintsTotal: number;
  outcome: string;
  solutionShown: boolean;
};
export type File = { path: string; content: string; hash: string };
export type Comparison = { passed: boolean; postmortem: string; files: { name: string; why: string; yours: string; reference: string; missing: boolean }[] };

export type DrillSummary = {
  id: string;
  title: string;
  summary: string;
  kind: "code" | "testing" | "architecture";
  language: string;
  level: string;
  minutes: number;
  progress: string;
  passed: boolean;
  started: boolean;
};
export type DrillCase = { title: string; example: boolean; status: "passed" | "failed" | "timed out" | "not run" | "skipped" | "crashed"; message: string };
export type TestsChecked = {
  tests: number;
  none: string;
  rejected: DrillCase[];
  own: boolean;
  unstable: string[];
  broken: { area: string; caught: boolean; note: string }[];
  changed: string[];
};
export type DrillChecked = { passed: boolean; build: string; limit: string; cases: DrillCase[]; testing: TestsChecked | null };
export type DrillView = DrillSummary & {
  task: string;
  workspace: string;
  edit: string[];
  ready: boolean;
  hints: string[];
  hintsTotal: number;
  outcome: string;
  solutionShown: boolean;
  lastCheck: DrillChecked | null;
  design?: Design;
  choices: Choice[];
};
export type DrillComparison = {
  passed: boolean;
  files: Comparison["files"];
  broken: { area: string; why: string; file: string; correct: string; broken: string }[];
};

type Failure = { error: string; consent?: string; confirm?: string; changed?: boolean };

/** The server said no, and why. */
export class Refused extends Error {
  status: number;
  body: Failure;
  constructor(status: number, body: Failure) {
    super(body.error);
    this.status = status;
    this.body = body;
  }
}

export const GONE = "This page is no longer connected. If you stopped `refault ui`, run it again and use the new page.";

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, body === undefined ? { method } : { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  } catch {
    throw new Refused(0, { error: GONE });
  }
  if (response.status === 401) throw new Refused(401, { error: GONE });
  const found = await response.json().catch(() => ({ error: `The server answered ${response.status}.` }));
  if (!response.ok) throw new Refused(response.status, found);
  return found as T;
}

export const get = <T,>(path: string) => call<T>("GET", path);
export const post = <T,>(path: string, body: unknown = {}) => call<T>("POST", path, body);
export const put = <T,>(path: string, body: unknown) => call<T>("PUT", path, body);

export const why = (error: unknown) => (error instanceof Error ? error.message : String(error));
