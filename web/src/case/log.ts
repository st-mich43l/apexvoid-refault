// How a recorded log is shown. Only the view changes: the full lines are kept
// for searching and copying.

export type LogLine = { full: string; time?: string; text: string };
export type Log = { lines: LogLine[]; width: 0 | 8 | 12 | 15 };

const CONTAINER = /^(\S+)\s+\| ?(.*)$/;
const TIMED = /^(?:\d{4}-\d\d-\d\d[T ])?(\d\d:\d\d:\d\d(?:\.\d+)?)(?:Z| UTC)? (.*)$/;

/**
 * Takes the container's name off when every line starts with the same one, and
 * the program's own repeat of it, and sets the time apart when most lines have one.
 */
export function readLog(output: string): Log {
  const full = output.replace(/\n$/, "").split("\n");
  const said = full.filter((line) => line.trim() !== "");
  const names = new Set(said.map((line) => CONTAINER.exec(line)?.[1]));
  const [name] = names;
  const one = names.size === 1 && name !== undefined;
  const bare = (line: string) => (one ? (CONTAINER.exec(line)?.[2] ?? line) : line);

  const timed = said.filter((line) => TIMED.test(bare(line))).length;
  const split = said.length > 0 && timed * 2 >= said.length;
  let lines: LogLine[] = full.map((line) => {
    const found = split ? TIMED.exec(bare(line)) : null;
    return found ? { full: line, time: found[1], text: found[2] } : { full: line, text: bare(line) };
  });

  // "counts-1" may also begin every message with "counts: ".
  const own = one ? `${name.replace(/-\d+$/, "")}: ` : "";
  if (own && lines.every((line) => line.full.trim() === "" || line.text.startsWith(own))) {
    lines = lines.map((line) => ({ ...line, text: line.text.slice(own.length) }));
  }

  const longest = Math.max(0, ...lines.map((line) => line.time?.length ?? 0));
  return { lines, width: longest === 0 ? 0 : longest <= 8 ? 8 : longest <= 12 ? 12 : 15 };
}
