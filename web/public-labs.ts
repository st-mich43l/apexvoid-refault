import { readdirSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const LABS = new URL("../labs/", import.meta.url);
const ID = "virtual:labs";

// lab.json also holds the hints, the answers and the reasons for the reference
// fix. Name every field the pages show, so that nothing else can ship.
function publicFields(lab: any) {
  const { id, title, summary, track, level, minutes, skills, source } = lab;
  return {
    id, title, summary, track, level, minutes, skills,
    source: { name: source.name, url: source.url },
    checks: lab.checks.map((check: any) => ({ id: check.id, title: check.title })),
  };
}

/** Serves the public part of every lab.json as `virtual:labs`. */
export function publicLabs(): Plugin {
  return {
    name: "public-labs",
    resolveId: (id) => (id === ID ? `\0${ID}` : undefined),
    load(id) {
      if (id !== `\0${ID}`) return;
      const names = readdirSync(LABS, { withFileTypes: true }).filter((entry) => entry.isDirectory()).map((entry) => entry.name);
      const labs = names.sort().map((name) => {
        const file = fileURLToPath(new URL(`${name}/lab.json`, LABS));
        this.addWatchFile(file);
        return publicFields(JSON.parse(readFileSync(file, "utf8")));
      });
      return `export default ${JSON.stringify(labs)};`;
    },
  };
}
