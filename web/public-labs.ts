import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";
import { cases } from "./case-content";
import { drills } from "./drill-content";

const LABS = new URL("../labs/", import.meta.url);
const ID = "virtual:labs";
const SITE = "https://refaultlab.apexvoid.net";

// lab.json also holds the hints, the answers and the reasons for the reference
// fix. Name every field the pages show, so that nothing else can ship.
function publicFields(lab: any) {
  const { id, title, summary, track, level, minutes, memory, elevated, skills, source } = lab;
  const stage = (name: string) => lab.questions.filter((q: any) => q.stage === name);
  return {
    // How many questions a case asks of the evidence, and the ids of the other two.
    asks: { evidence: stage("evidence").length, cause: stage("cause")[0]?.id, prevention: stage("prevention")[0]?.id },
    id, title, summary, track, level, minutes, memory, elevated, skills,
    source: { name: source.name, url: source.url },
    checks: lab.checks.map((check: any) => ({ id: check.id, title: check.title })),
  };
}

function readLabs() {
  const names = readdirSync(LABS, { withFileTypes: true }).filter((entry) => entry.isDirectory()).map((entry) => entry.name);
  const investigable = new Set(cases());
  return names.sort().map((name) => {
    const file = fileURLToPath(new URL(`${name}/lab.json`, LABS));
    return { file, ...publicFields(JSON.parse(readFileSync(file, "utf8"))), investigate: investigable.has(name) };
  });
}

const escape = (text: string) => text.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

type Page = { title: string; summary: string; path: string; image: string };

/** The built index.html with one page's title, description, address and preview image. */
function ownPage(index: string, { title, summary, path, image }: Page) {
  const values: Record<string, string> = {
    description: summary,
    "og:title": `${title} | Refault`,
    "og:description": summary,
    "og:url": `${SITE}${path}`,
    "og:image": `${SITE}/og/${image}.png`,
  };
  let page = index.replace(/<title>.*?<\/title>/, () => `<title>${escape(title)} | Refault</title>`);
  for (const [name, value] of Object.entries(values)) {
    const tag = new RegExp(`((?:name|property)="${name}" content=")[^"]*`);
    if (!tag.test(page)) throw new Error(`index.html has no meta tag for ${name}`);
    page = page.replace(tag, (_, start) => start + escape(value));
  }
  return page;
}

const INSTALL: Page = {
  title: "Set up your computer",
  summary: "What you need to fix a lab on your own machine, and the commands that install the runner.",
  path: "/install",
  image: "install",
};

const INTERVIEW: Page = {
  title: "Interview practice",
  summary: "Systems questions and design reviews, against a clock, in your browser.",
  path: "/interview",
  image: "interview",
};

const DRILL_LIST: Page = {
  title: "Drills",
  summary: "Short exercises about one skill: correct a system design, and see each scenario worked out.",
  path: "/drills",
  image: "drills",
};

/** Serves the public part of every lab.json as `virtual:labs`, and writes a page for each address. */
export function publicLabs(): Plugin {
  let out = "dist";
  return {
    name: "public-labs",
    configResolved: (config) => {
      out = join(config.root, config.build.outDir);
    },
    resolveId: (id) => (id === ID ? `\0${ID}` : undefined),
    load(id) {
      if (id !== `\0${ID}`) return;
      const labs = readLabs().map(({ file, ...lab }) => {
        this.addWatchFile(file);
        return lab;
      });
      return `export default ${JSON.stringify(labs)};`;
    },
    // Link previews do not run scripts, so each address needs its own HTML.
    writeBundle() {
      const index = readFileSync(join(out, "index.html"), "utf8");
      mkdirSync(join(out, "labs"), { recursive: true });
      for (const { id, title, summary, investigate } of readLabs()) {
        writeFileSync(join(out, "labs", `${id}.html`), ownPage(index, { title, summary, path: `/labs/${id}`, image: id }));
        if (!investigate) continue;
        mkdirSync(join(out, "labs", id), { recursive: true });
        writeFileSync(join(out, "labs", id, "investigate.html"), ownPage(index, { title: `Investigate: ${title}`, summary, path: `/labs/${id}/investigate`, image: id }));
      }
      writeFileSync(join(out, "interview.html"), ownPage(index, INTERVIEW));
      writeFileSync(join(out, "install.html"), ownPage(index, INSTALL));
      writeFileSync(join(out, "drills.html"), ownPage(index, DRILL_LIST));
      mkdirSync(join(out, "drills"), { recursive: true });
      for (const { id, title, summary } of drills()) {
        writeFileSync(join(out, "drills", `${id}.html`), ownPage(index, { title, summary, path: `/drills/${id}`, image: `drill-${id}` }));
      }
    },
  };
}
