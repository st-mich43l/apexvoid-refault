declare module "virtual:labs" {
  const labs: import("./labs").Lab[];
  export default labs;
}

declare module "virtual:runs" {
  /** Five recorded runs of one job: the time, the line it logged and the size of its file. */
  const runs: { time: string; line: string; bytes: number }[];
  export default runs;
}

declare module "virtual:drills" {
  /** Every drill, with nothing of what is asked for on its page. Only a design has hints here. */
  const drills: { id: string; kind: "code" | "testing" | "architecture"; language?: "go" | "python"; title: string; summary: string; level: "Entry" | "Mid" | "Senior"; minutes: number; hints: number }[];
  export default drills;
}

declare module "virtual:drill" {
  type Loader<T> = () => Promise<{ default: T }>;
  export const design: Record<string, Loader<{ task: string; design: import("./drill/model").Design }>>;
  export const hints: Record<string, Loader<string[]>>;
  export const answer: Record<string, Loader<import("./drill/Drill").Answer>>;
  /** Of a code or testing drill. */
  export const task: Record<string, Loader<string>>;
}

declare module "virtual:interview" {
  type Loader<T> = () => Promise<{ default: T }>;
  type Material = import("./interview/rules").Material;
  type Written = Record<string, import("./interview/rules").Written>;
  export const roles: { id: string; name: string; why: string; rounds: string[]; labs: string[] }[];
  export const material: Record<string, Record<string, string[]>>;
  export const systems: Record<string, Loader<Material>>;
  export const systemsWritten: Record<string, Loader<Written>>;
  export const reviews: Record<string, Loader<Material>>;
  export const reviewsWritten: Record<string, Loader<Written>>;
}

declare module "virtual:case" {
  type Loader<T> = () => Promise<{ default: T }>;
  export const evidence: Record<string, Loader<import("./case/content").Evidence>>;
  export const marks: Record<string, Loader<import("./case/rules").Key[]>>;
  export const choices: Record<string, Loader<import("./case/content").Choices>>;
  export const fix: Record<string, Loader<import("./case/content").Fix>>;
}
