// The website's copy of the model of architecture drills, against what the Go
// tests write. Needs Node 22.18 or newer.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { evaluate } from "../src/drill/model.ts";
import * as rules from "../src/drill/rules.ts";

const ROOT = new URL("../../", import.meta.url);
const read = (file) => JSON.parse(readFileSync(new URL(file, ROOT), "utf8"));
const shared = read("internal/drill/testdata/web.json");

// FNV-1a over the characters, as the Go test works it out.
function sum(outcomes) {
  const text = outcomes.map((o) => `${o.works} ${o.lost} ${o.twice}` + o.steps.map((s) => `|${s.rule} ${s.text}`).join("")).join("\n");
  let hash = 0x811c9dc5;
  for (let i = 0; i < text.length; i++) hash = Math.imul(hash ^ text.charCodeAt(i), 0x01000193) >>> 0;
  return hash.toString(16).padStart(8, "0");
}

for (const one of shared.designs) {
  test(`${one.name}: every set of changes comes to what it comes to in Go`, () => {
    const design = read(one.design);
    const scenarios = [...design.scenarios, ...(one.extra ?? [])];
    assert.deepEqual(scenarios.map((s) => evaluate(design, [], s)), one.start, "the design as given");
    let set = 0;
    for (let mask = 0; mask < 1 << design.changes.length; mask++) {
      const made = design.changes.filter((_, i) => mask & (1 << i)).map((c) => c.id);
      if (design.changes.some((c) => made.includes(c.id) && c.needs?.some((need) => !made.includes(need)))) continue;
      const outcomes = scenarios.map((s) => evaluate(design, made, s));
      assert.equal(sum(outcomes), one.sets[set], `with ${made.join(", ")}:\n${JSON.stringify(outcomes, null, 1)}`);
      set++;
    }
    assert.equal(set, one.sets.length);
  });
}

test("how a result is recorded", () => {
  assert.ok(shared.sessions.length > 4);
  for (const one of shared.sessions) {
    const progress = rules.begin();
    for (const step of one.steps) {
      if (step === "hint") rules.hint(progress, one.hints);
      else if (step === "solution") rules.showSolution(progress);
      else rules.recordPass(progress);
    }
    assert.deepEqual([progress.hintsUsed, progress.outcome ?? ""], [one.used, one.outcome], one.name);
  }
});

const checkout = read("drills/checkout-hangs-with-the-courier/design.json");

test("a change builds on another, and goes when that one does", () => {
  const progress = rules.begin();
  assert.equal(rules.choose(checkout, progress, "queue-worker"), false);
  assert.deepEqual(rules.needs(checkout, [], "queue-worker"), ["booking-queue"]);
  assert.equal(rules.choose(checkout, progress, "booking-queue"), true);
  assert.equal(rules.choose(checkout, progress, "booking-queue"), false);
  assert.equal(rules.choose(checkout, progress, "queue-worker"), true);
  assert.equal(rules.choose(checkout, progress, "no-such-change"), false);
  assert.deepEqual(rules.unexplained(checkout, progress), ["booking-queue", "queue-worker"]);
  rules.explain(progress, "booking-queue", "  ");
  rules.explain(progress, "queue-worker", "One more thing to run.");
  assert.deepEqual(rules.unexplained(checkout, progress), ["booking-queue"]);
  rules.undo(checkout, progress, "booking-queue");
  assert.deepEqual(progress.choices, []);
});

test("a design passes only within its budget", () => {
  const every = checkout.changes.map((c) => c.id);
  assert.equal(rules.judge(checkout, []).passed, false);
  assert.equal(rules.judge(checkout, every).passed, false);
  assert.ok(rules.judge(checkout, every).spent > checkout.budget);
});
