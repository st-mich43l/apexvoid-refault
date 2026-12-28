import labs from "virtual:labs"; // The public fields only: see public-labs.ts.

export type Lab = {
  id: string;
  title: string;
  summary: string;
  track: string;
  level: string;
  minutes: number;
  skills: string[];
  source: { name: string; url: string };
  checks: { id: string; title: string }[];
};

const briefs = import.meta.glob<string>("../../labs/*/BRIEF.md", { eager: true, query: "?raw", import: "default" });

export { labs };
export const findLab = (id: string) => labs.find((lab) => lab.id === id);
export const briefFor = (id: string) => briefs[`../../labs/${id}/BRIEF.md`] ?? "";

export const trackName: Record<string, string> = { devops: "DevOps", python: "Python", go: "Go" };

export const planned = [
  { title: "The disk that filled itself", track: "DevOps", summary: "One log file takes the whole service down." },
  { title: "The config file that doubled", track: "Go", summary: "A generated file grows past a limit nobody remembered." },
  { title: "Retries that made it worse", track: "Python", summary: "A short blip turns into a long outage." },
];
