// The drills the website can run, which are those of architecture: nothing of
// them runs anywhere. A list that every page may have, and then separate files
// that load only when they are reached: the design on the drill's page, the
// hints when one is asked for, and the example after a pass or on request.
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
    .filter((drill) => drill.kind === "architecture")
    .sort((a, b) => a.minutes - b.minutes || a.id.localeCompare(b.id));

// Name every field, so that nothing else can ship. drill.json also holds the
// hints, and solution.json the example and why.
const list = () => drills().map(({ id, title, summary, level, minutes, hints }) => ({ id, title, summary, level, minutes, hints: hints.length }));

const parts: Record<string, (id: string) => unknown> = {
  design(id) {
    const { zones, entry, request, patience, load, components, connections, work, requirements, budget, changes, scenarios } = json(`${id}/design.json`);
    return { task: text(`${id}/TASK.md`), design: { zones, entry, request, patience, load, components, connections, work, requirements, budget, changes, scenarios } };
  },
  hints: (id) => json(`${id}/drill.json`).hints,
  answer(id) {
    const { reference, why } = json(`${id}/solution.json`);
    return { reference, why };
  },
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
        const loaders = (part: string) => drills().map((drill) => `${JSON.stringify(drill.id)}: () => import(${JSON.stringify(`${ID}/${part}/${drill.id}`)})`).join(",\n");
        return Object.keys(parts).map((part) => `export const ${part} = {${loaders(part)}};`).join("\n");
      }
      if (!id.startsWith(`\0${ID}/`)) return;
      const [part, drill] = id.slice(`\0${ID}/`.length).split("/");
      for (const file of ["drill.json", "design.json", "solution.json", "TASK.md"]) this.addWatchFile(fileURLToPath(new URL(`${drill}/${file}`, DRILLS)));
      return `export default ${JSON.stringify(parts[part](drill))};`;
    },
  };
}
