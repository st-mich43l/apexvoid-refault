import type { Key } from "./rules";

export type Exhibit = { id: string; title: string; command: string; where?: string; output: string; leftOut: number };
export type SourceFile = { name: string; text: string };
export type Evidence = { recordedAt: string; exhibits: Exhibit[]; files: SourceFile[]; questions: { id: string; prompt: string }[] };
export type Choices = { questions: (Key & { prompt: string })[]; hints: string[] };
export type Fix = { postmortem: string; changes: { file: string; why: string; before: string; after: string }[] };
