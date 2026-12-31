// Fails when a hint or an answer reaches the built website before the step that
// asks for it. Run it after a build.
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import test from "node:test";

const LABS = new URL("../../labs/", import.meta.url);
const DIST = new URL("../dist/", import.meta.url);

// A minifier may escape quotes and line breaks, so compare without backslashes.
const plain = (text) => text.replaceAll("\\", "");

const entries = (dir) => readdirSync(dir, { withFileTypes: true });
const files = (dir) =>
  entries(dir).flatMap((entry) =>
    entry.isDirectory() ? files(new URL(`${entry.name}/`, dir)) : [new URL(entry.name, dir)],
  );
const read = (url) => (existsSync(url) ? readFileSync(url, "utf8") : "");

assert.ok(existsSync(DIST), "build the website first: npm run build");
const built = plain(files(DIST).map(read).join("\n"));
const labs = entries(LABS)
  .filter((entry) => entry.isDirectory())
  .map((entry) => {
    const dir = new URL(`${entry.name}/`, LABS);
    return { dir, ...JSON.parse(read(new URL("lab.json", dir))) };
  });

// Lines that only the reference fix has, long enough not to match by chance.
function solutionLines(lab) {
  const brief = read(new URL("BRIEF.md", lab.dir));
  return lab.solution.flatMap(({ file }) => {
    const broken = read(new URL(`workspace/${file}`, lab.dir));
    return read(new URL(`solution/${file}`, lab.dir))
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line.length >= 24 && !broken.includes(line) && !brief.includes(line));
  });
}

test("the build has the public text of every lab", () => {
  assert.ok(labs.length > 0);
  for (const lab of labs) {
    for (const text of [lab.title, lab.summary, ...lab.checks.map((check) => check.title)]) {
      assert.ok(built.includes(plain(text)), `${lab.id}: missing ${JSON.stringify(text)}`);
    }
  }
});

const caseOf = (lab) => read(new URL("case/recording.json", lab.dir));
const spoilers = (lab) => {
  const secrets = [
    ...lab.hints,
    ...lab.questions.flatMap((question) => [
      question.explanation,
      ...(question.options ?? []).flatMap((option) => [option.text, option.feedback]),
    ]),
    ...lab.solution.map((change) => change.why),
    ...solutionLines(lab),
  ].filter(Boolean);
  assert.ok(secrets.length > 10, `${lab.id}: found too little to look for`);
  return secrets;
};

test("a lab without a case has no hint, option, feedback, explanation or solution text in the build", () => {
  for (const lab of labs.filter((one) => !caseOf(one))) {
    const leaked = spoilers(lab).filter((text) => built.includes(plain(text)));
    assert.deepEqual(leaked, [], `${lab.id}: spoilers in the built website`);
  }
});

// The manifest says which files a page loads before the learner does anything:
// those it imports, not those it may import later.
const manifest = JSON.parse(read(new URL("manifest.json", DIST)));

const chunk = (key) => {
  assert.ok(manifest[key], `the build has no chunk ${key}`);
  return manifest[key];
};

function closure(keys, seen = new Set()) {
  for (const key of keys) {
    if (seen.has(key)) continue;
    seen.add(key);
    closure(chunk(key).imports ?? [], seen);
  }
  return seen;
}

const text = (keys) => plain([...closure(keys)].map((key) => read(new URL(chunk(key).file, DIST))).join("\n"));
const contains = (haystack, needles) => needles.filter((needle) => haystack.includes(plain(needle)));
const pages = plain(files(DIST).filter((url) => url.pathname.endsWith(".html")).map(read).join("\n"));

const cased = labs.filter(caseOf);

test("the first load of the site and of a case gives nothing away", () => {
  assert.ok(cased.length > 0, "found no case");
  for (const lab of cased) {
    const first = pages + text(["index.html", "src/pages/case/CasePage.tsx", `virtual:case/${lab.id}`]);
    assert.ok(first.includes(plain(lab.questions[0].prompt)), "the case is not in the first load");
    // Recorded output is evidence, and it too arrives only when it is opened.
    const outputs = JSON.parse(caseOf(lab)).items.flatMap((item) => item.output.split("\n")).map((line) => line.trim());
    const brief = read(new URL("BRIEF.md", lab.dir));
    const output = outputs.filter((line) => line.length >= 24 && !brief.includes(line));
    assert.ok(output.length > 20, "found too little output to look for");
    assert.deepEqual(contains(first, [...spoilers(lab), ...output]), [], `${lab.id}: in the first load`);
  }
});

test("each part of a case arrives only at its own step", () => {
  for (const lab of cased) {
    const part = (name) => text([`virtual:case/${lab.id}/${name}`]);
    const secrets = spoilers(lab);
    const items = Object.keys(manifest).filter((key) => key.startsWith(`virtual:case/${lab.id}/item/`));
    assert.ok(items.length > 10, "found too few pieces of evidence");
    for (const key of items) assert.deepEqual(contains(text([key]), secrets), [], `${key}: evidence with an answer`);

    const whys = lab.solution.map((change) => change.why);
    const choices = lab.questions.flatMap((q) => q.options ?? []);
    const after = [...lab.hints, ...lab.questions.map((q) => q.explanation), ...choices.map((o) => o.feedback).filter(Boolean), ...whys];
    const options = part("options");
    assert.equal(contains(options, choices.map((o) => o.text)).length, choices.length, "an option is missing");
    assert.deepEqual(contains(options, after), [], `${lab.id}: the options say more than the options`);

    for (const question of lab.questions) {
      const marking = part(`check/${question.id}`);
      assert.ok(marking.includes(plain(question.explanation)), `${question.id}: no explanation`);
      const others = lab.questions.filter((q) => q !== question).flatMap((q) => [q.explanation, ...(q.options ?? []).map((o) => o.feedback)]);
      assert.deepEqual(contains(marking, [...others.filter(Boolean), ...lab.hints, ...whys]), [], `${question.id}: its marking says more`);
    }
    assert.equal(contains(part("hints"), lab.hints).length, lab.hints.length);
    assert.equal(contains(part("solution"), whys).length, whys.length);
  }
});

// Interview material.
const shared = JSON.parse(read(new URL("../../interviews/systems.json", import.meta.url)));
const sets = [
  ...Object.entries(shared).map(([level, set]) => ({ key: `systems/${level}`, written: `systems-written/${level}`, set })),
  ...labs.flatMap((lab) => {
    const material = read(new URL("interview.json", lab.dir));
    if (!material) return [];
    return Object.entries(JSON.parse(material).designReview ?? {}).map(([level, set]) => ({ key: `review/${lab.id}/${level}`, written: `review-written/${lab.id}/${level}`, set }));
  }),
];
const asked = (set) => [set.opening, ...(set.numbers ?? []), ...set.questions.flatMap((q) => [q.prompt, ...q.followUps])];
const written = (set) => set.questions.flatMap((q) => [...Object.values(q.examples), ...(q.alsoAccept ?? []), q.source?.url].filter(Boolean));

test("no page loads an interview question or example before it is asked for", () => {
  const first = text(["index.html", "src/pages/interview/InterviewPage.tsx"]) + plain(read(new URL("index.html", DIST)) + read(new URL("interview.html", DIST)));
  assert.ok(sets.length > 40, "found too little to look for");
  assert.ok(first.includes("Practise the interview you are going to have"), "the interview page is not in the first load");
  for (const { key, set } of sets) {
    // Systems openings are one line of instructions, the same for every level.
    assert.deepEqual(contains(first, [...asked(set), ...written(set)]), [], `${key}: in the first load`);
  }
});

test("the questions arrive without their written examples", () => {
  for (const { key, written: after, set } of sets) {
    const questions = text([`virtual:interview/${key}`]);
    assert.equal(contains(questions, asked(set)).length, asked(set).length, `${key}: a question is missing`);
    assert.deepEqual(contains(questions, written(set)), [], `${key}: examples arrive with the questions`);
    assert.equal(contains(text([`virtual:interview/${after}`]), written(set).slice(0, 3)).length, 3, `${after}: examples are missing`);
  }
});
