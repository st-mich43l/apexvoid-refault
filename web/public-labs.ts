import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const LABS = new URL("../labs/", import.meta.url);
const ID = "virtual:labs";
const SITE = "https://refaultlab.apexvoid.net";

// lab.json also holds the hints, the answers and the reasons for the reference
// fix. Name every field the pages show, so that nothing else can ship.
function publicFields(lab: any) {
  const { id, title, summary, track, level, minutes, memory, elevated, skills, source } = lab;
  return {
    id, title, summary, track, level, minutes, memory, elevated, skills,
    source: { name: source.name, url: source.url },
    checks: lab.checks.map((check: any) => ({ id: check.id, title: check.title })),
  };
}

function readLabs() {
  const names = readdirSync(LABS, { withFileTypes: true }).filter((entry) => entry.isDirectory()).map((entry) => entry.name);
  return names.sort().map((name) => {
    const file = fileURLToPath(new URL(`${name}/lab.json`, LABS));
    return { file, ...publicFields(JSON.parse(readFileSync(file, "utf8"))) };
  });
}

const escape = (text: string) => text.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

/** The built index.html with one lab's title, description, address and preview image. */
function labPage(index: string, lab: { id: string; title: string; summary: string }) {
  const values: Record<string, string> = {
    description: lab.summary,
    "og:title": `${lab.title} | Refault`,
    "og:description": lab.summary,
    "og:url": `${SITE}/labs/${lab.id}`,
    "og:image": `${SITE}/og/${lab.id}.png`,
  };
  let page = index.replace(/<title>.*?<\/title>/, () => `<title>${escape(lab.title)} | Refault</title>`);
  for (const [name, value] of Object.entries(values)) {
    const tag = new RegExp(`((?:name|property)="${name}" content=")[^"]*`);
    if (!tag.test(page)) throw new Error(`index.html has no meta tag for ${name}`);
    page = page.replace(tag, (_, start) => start + escape(value));
  }
  return page;
}

/** Serves the public part of every lab.json as `virtual:labs`, and writes a page for each lab. */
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
    // Link previews do not run scripts, so each lab needs its own HTML.
    writeBundle() {
      const index = readFileSync(join(out, "index.html"), "utf8");
      mkdirSync(join(out, "labs"), { recursive: true });
      for (const lab of readLabs()) writeFileSync(join(out, "labs", `${lab.id}.html`), labPage(index, lab));
    },
  };
}
