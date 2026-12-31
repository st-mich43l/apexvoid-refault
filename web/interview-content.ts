// The interview material the website asks from, as separate files that load only
// when they are reached: questions first, written examples after an answer.
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const ROOT = new URL("../", import.meta.url);
const ID = "virtual:interview";
const LEVELS = ["entry", "mid", "senior", "staff"];

const json = (path: string) => JSON.parse(readFileSync(new URL(path, ROOT), "utf8"));

const labsWithMaterial = () =>
  readdirSync(new URL("labs/", ROOT), { withFileTypes: true })
    .filter((entry) => entry.isDirectory() && existsSync(new URL(`labs/${entry.name}/interview.json`, ROOT)))
    .map((entry) => entry.name)
    .sort();

const usable = (set: any) => (set?.questions ?? []).filter((question: any) => !question.needsReview);

// Name every field, so that nothing else can ship.
const asked = (set: any) => ({
  opening: set.opening,
  numbers: set.numbers ?? [],
  questions: usable(set).map(({ id, skill, prompt, followUps }: any) => ({ id, skill, prompt, followUps })),
});

const written = (set: any) =>
  Object.fromEntries(usable(set).map(({ id, examples, alsoAccept, source }: any) => [id, { examples, alsoAccept, source }]));

/** The sets of a round, by level or by lab and level. */
function sets(round: string): Map<string, any> {
  const found = new Map<string, any>();
  if (round === "systems") {
    for (const [level, set] of Object.entries(json("interviews/systems.json"))) if (usable(set).length) found.set(level, set);
    return found;
  }
  for (const lab of labsWithMaterial()) {
    const material = json(`labs/${lab}/interview.json`).designReview ?? {};
    for (const level of LEVELS) if (usable(material[level]).length) found.set(`${lab}/${level}`, material[level]);
  }
  return found;
}

function index(): string {
  const loaders = (round: string, kind: string) =>
    [...sets(round).keys()].map((key) => `${JSON.stringify(key)}: () => import(${JSON.stringify(`${ID}/${kind}/${key}`)})`).join(",\n");
  const roles = json("interviews/roles.json").map(({ id, name, why, rounds, labs }: any) => ({ id, name, why, rounds, labs }));
  // Which levels each lab has material for, for the rounds that run on the
  // learner's computer. Ids only.
  const material = Object.fromEntries(labsWithMaterial().map((lab) => {
    const all = json(`labs/${lab}/interview.json`);
    const levels = (round: any) => LEVELS.filter((level) => usable(round?.[level]).length);
    return [lab, { troubleshooting: levels(all.troubleshooting), "code-change": levels(all.codeChange) }];
  }));
  return `export const roles = ${JSON.stringify(roles)};
export const material = ${JSON.stringify(material)};
export const systems = {${loaders("systems", "systems")}};
export const systemsWritten = {${loaders("systems", "systems-written")}};
export const reviews = {${loaders("design-review", "review")}};
export const reviewsWritten = {${loaders("design-review", "review-written")}};`;
}

export function interviewContent(): Plugin {
  return {
    name: "interview-content",
    resolveId: (id) => (id === ID || id.startsWith(`${ID}/`) ? `\0${id}` : undefined),
    load(id) {
      if (id !== `\0${ID}` && !id.startsWith(`\0${ID}/`)) return;
      this.addWatchFile(fileURLToPath(new URL("interviews/systems.json", ROOT)));
      this.addWatchFile(fileURLToPath(new URL("interviews/roles.json", ROOT)));
      if (id === `\0${ID}`) return index();
      const [kind, ...rest] = id.slice(`\0${ID}/`.length).split("/");
      const set = sets(kind.startsWith("systems") ? "systems" : "design-review").get(rest.join("/"));
      if (!set) throw new Error(`no interview material for ${id.slice(1)}`);
      return `export default ${JSON.stringify(kind.endsWith("-written") ? written(set) : asked(set))};`;
    },
  };
}
