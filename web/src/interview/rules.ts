// The rules of interview practice in the browser. internal/interview is the
// reference: internal/interview/testdata/web.json is read by the tests of both,
// so change them together.

export type Level = { id: string; name: string; who: string };
export type Round = { id: string; name: string; what: string; minutes: number; levels: string[]; skills: string[] };

export const LEVELS: Level[] = [
  { id: "entry", name: "Entry", who: "First role, up to about two years" },
  { id: "mid", name: "Mid", who: "Owns services and joins on-call" },
  { id: "senior", name: "Senior", who: "Leads incidents" },
  { id: "staff", name: "Staff", who: "Sets direction across teams" },
];

const EVERY = ["entry", "mid", "senior", "staff"];

export const ROUNDS: Round[] = [
  { id: "troubleshooting", name: "Troubleshooting", what: "Find and fix a live failure while you explain your thinking", minutes: 45, levels: EVERY, skills: ["investigation", "cause", "fix", "prevention", "communication"] },
  { id: "code-change", name: "Code change", what: "Read unfamiliar code, change it, and prove the change", minutes: 45, levels: ["entry", "mid", "senior"], skills: ["reading", "change", "proof", "risk", "communication"] },
  { id: "systems", name: "Systems questions", what: "Linux, networks, databases and containers, with follow-ups", minutes: 30, levels: EVERY, skills: ["linux", "networks", "databases", "containers", "observability"] },
  { id: "design-review", name: "Design review", what: "Redesign a system so that its outage cannot repeat", minutes: 45, levels: ["mid", "senior", "staff"], skills: ["scope", "design", "failure", "trade-offs", "rollout"] },
  { id: "incident-story", name: "Incident story", what: "Tell what happened, what you did and what you learned", minutes: 30, levels: EVERY, skills: ["saw", "found", "changed", "next"] },
];

/** The rounds that need no running system and nothing from the learner's computer. */
export const WEB_ROUNDS = ["systems", "design-review"];

export const findLevel = (id: string) => LEVELS.find((level) => level.id === id);
export const findRound = (id: string) => ROUNDS.find((round) => round.id === id);

export const SKILLS: Record<string, string> = {
  linux: "Linux", networks: "Networks", databases: "Databases", containers: "Containers", observability: "Observability",
  scope: "Scope", design: "The design", failure: "Failure", "trade-offs": "Trade-offs", rollout: "Rollout",
};

export type Rating = "not yet" | "good" | "strong";
export const RATINGS: Rating[] = ["not yet", "good", "strong"];

export type Question = { id: string; skill: string; prompt: string; followUps: string[] };
export type Written = {
  examples: { notYet: string; good: string; strong: string };
  alsoAccept?: string[];
  source?: { name: string; url: string };
};

/** What the learner did with one question. "notes", then "follow", then "rate". */
export type Entry = { text: string; followUps: string[]; stage: "notes" | "follow" | "rate"; skipped?: boolean; late?: boolean; rating?: Rating };

/** Times are in milliseconds, and anchor is the last moment `used` was brought up to date. */
export type Clock = { limit: number; used: number; anchor: number; running: boolean; untimed?: boolean };

export type Interview = {
  id: number;
  level: string;
  round: string;
  lab?: string;
  role?: string;
  /** What the interviewer says first, and the invented numbers to reason with. */
  opening: string;
  numbers: string[];
  started: number;
  finished?: number;
  clock: Clock;
  /** Kept with the answers, so that a report outlives a change of the questions. */
  questions: Question[];
  next: number;
  answers: Record<string, Entry>;
  pauses: number;
};

/** Adds the time since the last look, if the clock is running. */
export function tick(clock: Clock, now: number): Clock {
  let used = clock.used;
  if (clock.running) {
    used += Math.max(now - clock.anchor, 0);
    if (!clock.untimed) used = Math.min(used, clock.limit);
  }
  return { ...clock, used, anchor: now };
}

export const timeLeft = (clock: Clock) => Math.max(clock.limit - clock.used, 0);
export const isOver = (clock: Clock) => !clock.untimed && clock.used >= clock.limit;

export type Material = { opening: string; numbers: string[]; questions: Question[] };

export function newInterview(start: { id: number; level: string; round: Round; lab?: string; role?: string; material: Material; now: number }): Interview {
  const { id, level, round, lab, role, material, now } = start;
  return {
    id, level, round: round.id, lab, role, ...material, started: now, next: 0, answers: {}, pauses: 0,
    clock: { limit: round.minutes * 60_000, used: 0, anchor: now, running: true },
  };
}

export function pause(interview: Interview, now: number): boolean {
  if (interview.finished) return false;
  interview.clock = tick(interview.clock, now);
  if (isOver(interview.clock) || !interview.clock.running) return false;
  interview.clock.running = false;
  interview.pauses++;
  return true;
}

/** After the time has ended, the learner has to ask to carry on without it. */
export function resume(interview: Interview, now: number, untimed: boolean): boolean {
  if (interview.finished) return false;
  interview.clock = tick(interview.clock, now);
  if (isOver(interview.clock)) {
    if (!untimed) return false;
    interview.clock.untimed = true;
  }
  interview.clock.running = true;
  return true;
}

export function finish(interview: Interview, now: number): boolean {
  if (interview.finished) return false;
  interview.clock = { ...tick(interview.clock, now), running: false };
  interview.finished = now;
  return true;
}

export const current = (interview: Interview): Question | undefined => interview.questions[interview.next];

export function entryOf(interview: Interview, id: string): Entry {
  return interview.answers[id] ?? { text: "", followUps: [], stage: "notes" };
}

/** Changes the entry of the current question. Nothing changes a finished interview. */
function change(interview: Interview, now: number, from: Entry["stage"][], edit: (entry: Entry) => void): boolean {
  const question = current(interview);
  if (interview.finished || !question) return false;
  interview.clock = tick(interview.clock, now);
  const entry = entryOf(interview, question.id);
  if (!from.includes(entry.stage)) return false;
  edit(entry);
  interview.answers[question.id] = entry;
  return true;
}

/** Saves notes as they are typed. */
export const write = (interview: Interview, now: number, text: string, followUps: string[]) =>
  change(interview, now, ["notes", "follow"], (entry) => Object.assign(entry, { text, followUps }));

/** An answer typed while the time ran out is kept and marked, never thrown away. */
export function answer(interview: Interview, now: number): boolean {
  const question = current(interview);
  if (!question || entryOf(interview, question.id).text.trim() === "") return false;
  return change(interview, now, ["notes"], (entry) => {
    entry.stage = "follow";
    entry.late = isOver(interview.clock) || undefined;
  });
}

export const skip = (interview: Interview, now: number) =>
  change(interview, now, ["notes"], (entry) => Object.assign(entry, { stage: "rate", skipped: true }));

export const showExamples = (interview: Interview, now: number) =>
  change(interview, now, ["follow"], (entry) => (entry.stage = "rate"));

/** Saves the rating, or none, and moves to the next question. A skipped one has none. */
export function rate(interview: Interview, now: number, rating: Rating | ""): boolean {
  const moved = change(interview, now, ["rate"], (entry) => (entry.rating = entry.skipped ? undefined : rating || undefined));
  if (moved) interview.next++;
  return moved;
}

/** One question for each area, preferring those not asked before. */
export function draw<T extends { id: string; skill: string }>(pool: T[], asked: string[], pick: (n: number) => number): T[] {
  const drawn: T[] = [];
  for (const area of findRound("systems")!.skills) {
    const all = pool.filter((question) => question.skill === area);
    const fresh = all.filter((question) => !asked.includes(question.id));
    const from = fresh.length > 0 ? fresh : all;
    if (from.length > 0) drawn.push(from[pick(from.length)]);
  }
  return drawn;
}

/** A lab not practised before, if there is one, and not the last one if there is another. */
export function chooseLab(candidates: string[], done: string[], previous: string, pick: (n: number) => number): { lab: string; seen: boolean } | undefined {
  let open = candidates.filter((id) => !done.includes(id));
  const seen = open.length === 0;
  if (seen) open = candidates;
  if (open.length === 0) return undefined;
  if (open.length > 1) open = open.filter((id) => id !== previous);
  return { lab: open[pick(open.length)], seen };
}

export type Row = {
  skill: string;
  prompt: string;
  notes: string;
  followUps: { asked: string; notes: string }[];
  answered: boolean;
  late: boolean;
  rating?: Rating;
  /** The mark above the one given. Absent for a strong answer and for one not rated. */
  nextMark?: Rating;
  nextStep?: string;
};

export function rows(interview: Interview, written: Record<string, Written>): Row[] {
  return interview.questions.map((question) => {
    const entry = entryOf(interview, question.id);
    const examples = written[question.id]?.examples;
    const next = entry.rating === "not yet" ? "good" : entry.rating === "good" ? "strong" : undefined;
    return {
      skill: question.skill,
      prompt: question.prompt,
      notes: entry.text,
      followUps: question.followUps.map((asked, i) => ({ asked, notes: entry.followUps[i] ?? "" })),
      answered: !entry.skipped && entry.text.trim() !== "",
      late: entry.late ?? false,
      rating: entry.rating,
      nextMark: next && examples ? next : undefined,
      nextStep: next && examples ? (next === "good" ? examples.good : examples.strong) : undefined,
    };
  });
}

export const verdict = (row: Row) => (!row.answered ? "not answered" : row.rating ?? "not rated");

export function clockText(ms: number): string {
  const seconds = Math.floor(ms / 1000);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

export function timeUsed(clock: Clock): string {
  return clock.untimed
    ? `Time used: ${clockText(clock.used)}. It went past the ${clockText(clock.limit)} limit, and you carried on without the clock.`
    : `Time used: ${clockText(clock.used)} of ${clockText(clock.limit)}.`;
}

export const OWN_RATINGS = "These ratings are your own, made against the written examples for your level. There is no total score, and nothing here says whether anyone would hire you.";

const quote = (text: string) => `> ${text.trim().replaceAll("\n", "\n> ")}`;

export function markdown(interview: Interview, report: Row[], facts: { role?: string; lab?: { title: string; source: { name: string; url: string } } }): string {
  const level = findLevel(interview.level)?.name ?? interview.level;
  const round = findRound(interview.round)?.name.toLowerCase() ?? interview.round;
  const date = new Date(interview.started).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" });
  const head = [`${level}, ${round}, ${date}.`];
  if (facts.role) head.push(`Path: ${facts.role}.`);
  if (facts.lab) head.push(`The lab was "${facts.lab.title}", from ${facts.lab.source.name}: ${facts.lab.source.url}`);
  head.push(`${timeUsed(interview.clock)} Pauses: ${interview.pauses}.`);

  const parts = ["# Interview report", head.join("  \n"), "## Rated by you, against the written examples"];
  for (const row of report) {
    parts.push(`### ${SKILLS[row.skill] ?? row.skill}: ${verdict(row)}${row.late ? " (after the time ended)" : ""}`, row.prompt);
    if (row.notes.trim()) parts.push(quote(row.notes));
    for (const follow of row.followUps) if (follow.notes.trim()) parts.push(`Follow-up: ${follow.asked}`, quote(follow.notes));
    if (row.nextStep) parts.push(`To reach ${row.nextMark}: ${row.nextStep}`);
  }
  parts.push(OWN_RATINGS);
  return parts.join("\n\n") + "\n";
}
