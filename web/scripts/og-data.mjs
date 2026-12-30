// What a lab's preview image shows, shared by the script that draws it and the test that checks it.
import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";

const LABS = new URL("../../labs/", import.meta.url);
export const TRACKS = { devops: "DevOps", python: "Python", go: "Go", node: "Node.js" };

export const cards = () => {
  const labs = readdirSync(LABS, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => JSON.parse(readFileSync(new URL(`${entry.name}/lab.json`, LABS), "utf8")))
    .map(({ id, title, summary, track, minutes }) => ({ id, title, summary, facts: `${TRACKS[track]}, ${minutes} min` }));
  const home = { id: "home", title: "The log says completed. The file is empty.", summary: "Real production outages, rebuilt as systems you run on your own machine.", facts: "refaultlab.apexvoid.net" };
  return [home, ...labs.sort((a, b) => a.id.localeCompare(b.id))];
};

export const stamp = ({ title, summary, facts }) => createHash("sha256").update(JSON.stringify([title, summary, facts])).digest("hex").slice(0, 16);
