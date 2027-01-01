// What a lab's preview image shows, shared by the script that draws it and the test that checks it.
import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";

const LABS = new URL("../../labs/", import.meta.url);
export const TRACKS = { devops: "DevOps", python: "Python", go: "Go", node: "Node.js" };

export const cards = () => {
  const labs = readdirSync(LABS, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => JSON.parse(readFileSync(new URL(`${entry.name}/lab.json`, LABS), "utf8")))
    .map(({ id, title, summary, track, minutes }) => ({ id, title, summary, facts: `${TRACKS[track]}, ${minutes} min`, path: `/labs/${id}`, lab: true }));
  const interview = { id: "interview", title: "Practise the interview you are going to have", summary: "Systems questions and design reviews, against a clock, in your browser.", facts: "refaultlab.apexvoid.net/interview", path: "/interview" };
  const home = { id: "home", path: "/", title: "The log says completed. The file is empty.", summary: "Real production outages, rebuilt as systems you run on your own machine.", facts: "refaultlab.apexvoid.net" };
  const install = { id: "install", path: "/install", title: "Set up your computer", summary: "What you need to fix a lab on your own machine, and the commands that install the runner.", facts: "refaultlab.apexvoid.net/install" };
  return [home, interview, install, ...labs.sort((a, b) => a.id.localeCompare(b.id))];
};

export const stamp = ({ title, summary, facts }) => createHash("sha256").update(JSON.stringify([title, summary, facts])).digest("hex").slice(0, 16);
