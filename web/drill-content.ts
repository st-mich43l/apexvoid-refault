// The drills of the website. An architecture drill runs here, as nothing of it
// runs anywhere; a code or testing drill only shows its task, and how to start
// it on a computer. A list that every page may have, and then separate files
// that load only when they are reached: a task or a design on the drill's page,
// a design's hints when one is asked for, and its example after a pass or on
// request. Nothing else of a drill ever ships.
import { readdirSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const DRILLS = new URL("../drills/", import.meta.url);
const LIST = "virtual:drills";
const ID = "virtual:drill";

const text = (path: string) => readFileSync(new URL(path, DRILLS), "utf8");
const json = (path: string) => JSON.parse(text(path));

export const drills = () =>
  readdirSync(DRILLS, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => json(`${entry.name}/drill.json`))
    .sort((a, b) => a.minutes - b.minutes || a.id.localeCompare(b.id));

// Name every field, so that nothing else can ship. drill.json also holds the
// hints, what a check tries, and why; solution.json the example and why.
const list = () =>
  drills().map(({ id, kind, language, title, summary, level, minutes, hints }) => ({
    id, kind, language, title, summary, level, minutes, hints: kind === "architecture" ? hints.length : 0,
  }));

const design = (kind: string) => kind === "architecture";
const parts: Record<string, { of: (kind: string) => boolean; load: (id: string) => unknown }> = {
  design: {
    of: design,
    load(id) {
      const { zones, entry, request, patience, load, components, connections, work, requirements, budget, changes, scenarios } = json(`${id}/design.json`);
      return { task: text(`${id}/TASK.md`), design: { zones, entry, request, patience, load, components, connections, work, requirements, budget, changes, scenarios } };
    },
  },
  hints: { of: design, load: (id) => json(`${id}/drill.json`).hints },
  answer: {
    of: design,
    load(id) {
      const { reference, why } = json(`${id}/solution.json`);
      return { reference, why };
    },
  },
  task: { of: (kind) => !design(kind), load: (id) => text(`${id}/TASK.md`) },
};

export function drillContent(): Plugin {
  return {
    name: "drill-content",
    resolveId: (id) => (id === LIST || id === ID || id.startsWith(`${ID}/`) ? `\0${id}` : undefined),
    load(id) {
      if (id === `\0${LIST}`) {
        for (const drill of drills()) this.addWatchFile(fileURLToPath(new URL(`${drill.id}/drill.json`, DRILLS)));
        return `export default ${JSON.stringify(list())};`;
      }
      if (id === `\0${ID}`) {
        const loaders = (part: string) => drills().filter((drill) => parts[part].of(drill.kind))
          .map((drill) => `${JSON.stringify(drill.id)}: () => import(${JSON.stringify(`${ID}/${part}/${drill.id}`)})`).join(",\n");
        return Object.keys(parts).map((part) => `export const ${part} = {${loaders(part)}};`).join("\n");
      }
      if (!id.startsWith(`\0${ID}/`)) return;
      const [part, drill] = id.slice(`\0${ID}/`.length).split("/");
      const files = part === "task" ? ["TASK.md"] : ["drill.json", "design.json", "solution.json", "TASK.md"];
      for (const file of files) this.addWatchFile(fileURLToPath(new URL(`${drill}/${file}`, DRILLS)));
      return `export default ${JSON.stringify(parts[part].load(drill))};`;
    },
  };
}
