import all from "virtual:labs"; // The public fields only: see public-labs.ts.

export type Lab = {
  id: string;
  title: string;
  summary: string;
  track: string;
  level: string;
  minutes: number;
  memory: number;
  elevated?: boolean;
  investigate: boolean; // Its evidence is recorded, so it can be investigated here.
  skills: string[];
  source: { name: string; url: string };
  checks: { id: string; title: string }[];
};

const TRACKS = ["devops", "python", "go", "node"];

// Listed by track, then by title, as in docs/design/home.html.
export const labs = [...all].sort((a, b) => TRACKS.indexOf(a.track) - TRACKS.indexOf(b.track) || a.title.localeCompare(b.title));

const briefs = import.meta.glob<string>("../../labs/*/BRIEF.md", { eager: true, query: "?raw", import: "default" });

export const findLab = (id: string) => labs.find((lab) => lab.id === id);
export const briefFor = (id: string) => briefs[`../../labs/${id}/BRIEF.md`] ?? "";

export const trackName: Record<string, string> = { devops: "DevOps", python: "Python", go: "Go", node: "Node.js" };
