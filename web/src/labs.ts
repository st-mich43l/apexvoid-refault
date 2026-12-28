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

const manifests = import.meta.glob<Lab>("../../labs/*/lab.json", { eager: true, import: "default" });
const briefs = import.meta.glob<string>("../../labs/*/BRIEF.md", { eager: true, query: "?raw", import: "default" });

export const labs = Object.values(manifests);
export const findLab = (id: string) => labs.find((lab) => lab.id === id);
export const briefFor = (id: string) => briefs[`../../labs/${id}/BRIEF.md`] ?? "";

export const trackName: Record<string, string> = { devops: "DevOps", python: "Python", go: "Go" };

export const planned = [
  { title: "The disk that filled itself", track: "DevOps", summary: "One log file takes the whole service down." },
  { title: "The config file that doubled", track: "Go", summary: "A generated file grows past a limit nobody remembered." },
  { title: "Small transactions, empty pool", track: "Python", summary: "The database is idle, and every request still times out." },
  { title: "Retries that made it worse", track: "Python", summary: "A short blip turns into a long outage." },
];
