// The screens of `refault ui` live beside the website's source. Fails when any of
// them reaches the published files. Run it after a build.
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import test from "node:test";

const PUBLIC = new URL("../dist/", import.meta.url);
const LOCAL = new URL("../../internal/ui/dist/", import.meta.url);

const text = (dir) =>
  readdirSync(dir, { withFileTypes: true, recursive: true })
    .filter((entry) => entry.isFile() && /\.(html|js|css|json)$/.test(entry.name))
    .map((entry) => readFileSync(`${entry.parentPath}/${entry.name}`, "utf8"))
    .join("\n");

test("the page of control states is for development only", () => {
  assert.ok(existsSync(new URL("../states.html", import.meta.url)), "the page itself is missing");
  assert.ok(!existsSync(new URL("states.html", PUBLIC)), "states.html reached the public website");
});

// Each is in the local screens: the API, their styles and their own words.
const ONLY_LOCAL = ["/api/solution", "/api/file", "ui-case", "This page is no longer connected"];

test("the public website contains nothing of refault ui", () => {
  assert.ok(existsSync(PUBLIC), "build the website first: npm run build");
  const local = text(LOCAL), published = text(PUBLIC);
  for (const mark of ONLY_LOCAL) {
    assert.ok(local.includes(mark), `the test is out of date: "${mark}" is not in the local screens`);
    assert.ok(!published.includes(mark), `"${mark}" reached the public website`);
  }
});
