// The levels and tracks of the labs, as both apps name and order them.
export const GROUPS = [
  ["Entry", "Start here. One fault, clear evidence."],
  ["Mid", "The obvious fix does not hold."],
  ["Senior", "Several systems, and a choice to defend."],
] as const;

export const TRACKS = ["devops", "python", "go", "node"];

export const trackName: Record<string, string> = { devops: "DevOps", python: "Python", go: "Go", node: "Node.js" };
