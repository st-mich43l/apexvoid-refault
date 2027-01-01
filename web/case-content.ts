// The material of a case, as separate files that load only when the learner
// reaches the step that needs them: the evidence first, then the marks of the
// evidence questions, then the options and hints, then the fix.
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const LABS = new URL("../labs/", import.meta.url);
const ID = "virtual:case";
const RUNS = "virtual:runs";
const SHOWN = "backups-that-never-ran";

const text = (path: string) => readFileSync(new URL(path, LABS), "utf8");
const json = (path: string) => JSON.parse(text(path));

/** The labs with recorded evidence. */
export const cases = () =>
  readdirSync(LABS, { withFileTypes: true })
    .filter((entry) => entry.isDirectory() && existsSync(new URL(`${entry.name}/recording.json`, LABS)))
    .map((entry) => entry.name)
    .sort();

const shownCommand = (exhibit: any) => (exhibit.logs ? `refault logs ${exhibit.logs}` : exhibit.run);

/** The last five backup runs in the first lab's recording, for the home page. */
function runs() {
  const { outputs } = json(`${SHOWN}/recording.json`);
  const listed = outputs.files.output.matchAll(/^-\S+\s+\d+\s+\S+\s+\S+\s+(\d+)\s+\w{3}\s+\d+\s+\d\d:\d\d\s+(\S+)$/gm);
  const sizes = new Map([...listed].map(([, bytes, file]) => [file, Number(bytes)]));
  const said = [...outputs.log.output.matchAll(/^(?:\S+\s+\| )?(\S{10}T(\d\d:\d\d):\d\dZ backup completed: \/backups\/(\S+))$/gm)];
  if (said.length < 5) throw new Error(`${SHOWN}: ${said.length} runs are recorded, the home page needs 5: run scripts/record-case.py ${SHOWN}`);
  return said.slice(-5).map(([, line, time, file]) => {
    // The home page draws each file as a flat, empty line.
    if (sizes.get(file) !== 0) throw new Error(`${SHOWN}: ${file} is not recorded as an empty file`);
    return { time, line, bytes: 0 };
  });
}

// Name every field, so that nothing else can ship. What an exhibit proves is
// never one of them.
const parts: Record<string, (id: string) => unknown> = {
  evidence(id) {
    const [lab, one, recording] = [json(`${id}/lab.json`), json(`${id}/case.json`), json(`${id}/recording.json`)];
    return {
      recordedAt: recording.recordedAt,
      exhibits: one.exhibits.map((exhibit: any) => {
        const found = recording.outputs[exhibit.id];
        if (!found) throw new Error(`${id}: "${exhibit.id}" is not recorded: run scripts/record-case.py ${id}`);
        return {
          id: exhibit.id, title: exhibit.title, command: shownCommand(exhibit),
          where: exhibit.logs ? undefined : exhibit.service && exhibit.service !== lab.shell ? exhibit.service : undefined,
          output: found.output, leftOut: found.leftOut,
        };
      }),
      files: one.files.map((name: string) => ({ name, text: text(`${id}/workspace/${name}`) })),
      questions: lab.questions.filter((q: any) => q.stage === "evidence").map((q: any) => ({ id: q.id, prompt: q.prompt })),
    };
  },
  marks(id) {
    const expected = json(`${id}/recording.json`).expected;
    return json(`${id}/lab.json`).questions.filter((q: any) => q.stage === "evidence").map((q: any) => {
      const accept = q.probe ? [expected[q.id]] : q.accept;
      if (!accept?.[0]) throw new Error(`${id}: no recorded value for ${q.id}: run scripts/record-case.py ${id}`);
      return { id: q.id, stage: q.stage, accept, explanation: q.explanation };
    });
  },
  choices(id) {
    const lab = json(`${id}/lab.json`);
    return {
      questions: lab.questions.filter((q: any) => q.stage !== "evidence").map((q: any) => ({
        id: q.id, stage: q.stage, prompt: q.prompt, explanation: q.explanation,
        options: q.options.map((o: any) => ({ id: o.id, text: o.text, correct: o.correct, feedback: o.feedback })),
      })),
      hints: lab.hints,
    };
  },
  fix(id) {
    return {
      postmortem: text(`${id}/POSTMORTEM.md`),
      changes: json(`${id}/lab.json`).solution.map(({ file, why }: any) => {
        const broken = `${id}/workspace/${file}`;
        return { file, why, before: existsSync(new URL(broken, LABS)) ? text(broken) : "", after: text(`${id}/solution/${file}`) };
      }),
    };
  },
};

export function caseContent(): Plugin {
  return {
    name: "case-content",
    resolveId: (id) => (id === RUNS || id === ID || id.startsWith(`${ID}/`) ? `\0${id}` : undefined),
    load(id) {
      if (id === `\0${RUNS}`) {
        this.addWatchFile(fileURLToPath(new URL(`${SHOWN}/recording.json`, LABS)));
        return `export default ${JSON.stringify(runs())};`;
      }
      if (id === `\0${ID}`) {
        const loaders = (part: string) => cases().map((lab) => `${JSON.stringify(lab)}: () => import(${JSON.stringify(`${ID}/${part}/${lab}`)})`).join(",\n");
        return Object.keys(parts).map((part) => `export const ${part} = {${loaders(part)}};`).join("\n");
      }
      if (!id.startsWith(`\0${ID}/`)) return;
      const [part, lab] = id.slice(`\0${ID}/`.length).split("/");
      for (const file of ["lab.json", "case.json", "recording.json"]) this.addWatchFile(fileURLToPath(new URL(`${lab}/${file}`, LABS)));
      return `export default ${JSON.stringify(parts[part](lab))};`;
    },
  };
}
