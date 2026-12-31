// The cases a learner can investigate on the website, one small file for each
// thing that gives something away: an output loads when it is opened, the
// options after a prediction, the marking after an answer, the post-mortem and
// the fix at the end.
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const LABS = new URL("../labs/", import.meta.url);
const ID = "virtual:case";
const LIST = "virtual:cases";

const text = (path: string) => readFileSync(new URL(path, LABS), "utf8");
const json = (path: string) => JSON.parse(text(path));

export const hasCase = (lab: string) => existsSync(new URL(`${lab}/case/case.json`, LABS));

export const casesOfLabs = () =>
  readdirSync(LABS, { withFileTypes: true }).filter((entry) => entry.isDirectory() && hasCase(entry.name)).map((entry) => entry.name).sort();

const files = (dir: string, under = ""): string[] =>
  readdirSync(new URL(`${dir}${under}`, LABS)).sort().flatMap((name) =>
    statSync(new URL(`${dir}${under}${name}`, LABS)).isDirectory() ? files(dir, `${under}${name}/`) : [`${under}${name}`],
  );

/** What a learner may look at, by id: recorded commands, then workspace files. */
function evidence(lab: string) {
  const listed = json(`${lab}/case/case.json`).items;
  const recording = json(`${lab}/case/recording.json`);
  const outputs = new Map<string, any>(recording.items.map((item: any) => [item.id, item]));
  const found = new Map<string, { kind: "run" | "file"; name: string; content: object }>();
  for (const { id, name } of listed) {
    const item = outputs.get(id);
    if (!item) throw new Error(`${lab}: ${id} is not recorded. Run scripts/record-case.sh ${lab}`);
    const { service, command, output, leftOut } = item;
    found.set(id, { kind: "run", name, content: { service, command, output, leftOut } });
  }
  for (const path of files(`${lab}/workspace/`)) {
    const id = `file-${path.toLowerCase().replace(/[^a-z0-9]+/g, "-")}`;
    found.set(id, { kind: "file", name: path, content: { output: text(`${lab}/workspace/${path}`) } });
  }
  return { recordedAt: recording.recordedAt as string, expected: recording.expected as Record<string, string>, items: found };
}

/** A shortest line edit from a to b, as [" " | "-" | "+", line]. */
export function diff(a: string, b: string): [string, string][] {
  const lines = (s: string) => s.replace(/\r\n/g, "\n").replace(/\n$/, "").split("\n");
  const x = a ? lines(a) : [];
  const y = b ? lines(b) : [];
  const common = Array.from({ length: x.length + 1 }, () => new Array<number>(y.length + 1).fill(0));
  for (let i = x.length - 1; i >= 0; i--) {
    for (let j = y.length - 1; j >= 0; j--) common[i][j] = x[i] === y[j] ? common[i + 1][j + 1] + 1 : Math.max(common[i + 1][j], common[i][j + 1]);
  }
  const ops: [string, string][] = [];
  let i = 0;
  let j = 0;
  while (i < x.length || j < y.length) {
    if (i < x.length && j < y.length && x[i] === y[j]) ops.push([" ", x[i++]]), j++;
    else if (i < x.length && (j === y.length || common[i + 1][j] >= common[i][j + 1])) ops.push(["-", x[i++]]);
    else ops.push(["+", y[j++]]);
  }
  return ops;
}

const load = (path: string) => `() => import(${JSON.stringify(`${ID}/${path}`)})`;
const loaders = (entries: [string, string][]) => `{${entries.map(([key, path]) => `${JSON.stringify(key)}: ${load(path)}`).join(",")}}`;

/** The module of one case: names and prompts, and how to fetch the rest. */
function index(lab: string): string {
  const { questions, hints } = json(`${lab}/lab.json`);
  const { recordedAt, items } = evidence(lab);
  // Name every field, so that nothing else can ship.
  const list = [...items].map(([id, { kind, name }]) => ({ id, kind, name }));
  const asked = questions.map(({ id, stage, type, prompt }: any) => ({ id, stage, type, prompt }));
  return `export default {
  recordedAt: ${JSON.stringify(recordedAt)},
  items: ${JSON.stringify(list)},
  questions: ${JSON.stringify(asked)},
  hintCount: ${hints.length},
  item: ${loaders([...items.keys()].map((id) => [id, `${lab}/item/${id}`]))},
  check: ${loaders(asked.map(({ id }: any) => [id, `${lab}/check/${id}`]))},
  options: ${load(`${lab}/options`)},
  hints: ${load(`${lab}/hints`)},
  solution: ${load(`${lab}/solution`)},
};`;
}

function part(lab: string, kind: string, name: string): unknown {
  const all = json(`${lab}/lab.json`);
  const question = all.questions.find((one: any) => one.id === name);
  switch (kind) {
    case "item":
      return evidence(lab).items.get(name)?.content;
    case "options": // Text only: which one is right arrives with the marking.
      return Object.fromEntries(all.questions.filter((q: any) => q.type === "choice").map((q: any) => [q.id, q.options.map(({ id, text }: any) => ({ id, text }))]));
    case "check": {
      if (!question) return undefined;
      const { explanation, options, accept, probe } = question;
      if (question.type === "choice") return { explanation, options: options.map(({ id, text, correct, feedback }: any) => ({ id, text, correct, feedback })) };
      // A measured value is the one from the same run as the recorded output.
      return { explanation, accept: probe ? [evidence(lab).expected[name]] : accept };
    }
    case "hints":
      return all.hints;
    case "solution":
      return {
        postmortem: text(`${lab}/POSTMORTEM.md`),
        files: all.solution.map(({ file, why }: any) => {
          const before = existsSync(new URL(`${lab}/workspace/${file}`, LABS)) ? text(`${lab}/workspace/${file}`) : "";
          return { file, why, diff: diff(before, text(`${lab}/solution/${file}`)) };
        }),
      };
  }
}

export function caseContent(): Plugin {
  return {
    name: "case-content",
    resolveId: (id) => (id === LIST || id.startsWith(`${ID}/`) ? `\0${id}` : undefined),
    load(id) {
      if (id === `\0${LIST}`) return `export default ${loaders(casesOfLabs().map((lab) => [lab, lab]))};`;
      if (!id.startsWith(`\0${ID}/`)) return;
      const [lab, kind, name = ""] = id.slice(`\0${ID}/`.length).split("/");
      for (const file of ["lab.json", "case/case.json", "case/recording.json"]) this.addWatchFile(fileURLToPath(new URL(`${lab}/${file}`, LABS)));
      if (!kind) return index(lab);
      const content = part(lab, kind, name);
      if (content === undefined) throw new Error(`no case material for ${id.slice(1)}`);
      return `export default ${JSON.stringify(content)};`;
    },
  };
}
