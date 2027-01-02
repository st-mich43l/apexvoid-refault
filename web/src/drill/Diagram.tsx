// A design drawn from its data: one row for each step away from where requests
// arrive, two boxes wide at most, so that it is read on a phone too. A solid
// line is a call that is waited for, a dashed one is not. Each line has the
// number it has in the list below.

import { componentMark, connectionMark, KIND } from "./describe.ts";
import type { Component, Design, System } from "./model.ts";

const BOX = 150;
const GAP = 16;
const GUTTER = 24; // Room at each side for lines that pass a row by.
const WIDTH = 2 * BOX + GAP + 2 * GUTTER;
const BETWEEN = 60;
const TURN = 11; // How far from a box a line turns aside.
const LINE = 17;

/** Breaks text between words into lines of about this many characters. */
function wrap(text: string, most: number): string[] {
  const lines: string[] = [];
  for (const word of text.split(" ")) {
    const last = lines[lines.length - 1];
    if (last !== undefined && last.length + word.length < most) lines[lines.length - 1] = `${last} ${word}`;
    else lines.push(word);
  }
  return lines;
}

/** The rows: how far each component is from the entry, by the longest way. */
function rows(design: Design, system: System): Component[][] {
  const depth = new Map([[design.entry, 0]]);
  for (let pass = 0; pass < system.components.length; pass++) {
    for (const c of system.connections) {
      const from = depth.get(c.from);
      if (from !== undefined && c.to !== design.entry && (depth.get(c.to) ?? -1) <= from && from < system.components.length) depth.set(c.to, from + 1);
    }
  }
  const deepest = Math.max(...depth.values());
  const all: Component[][] = [];
  for (let d = 0; d <= deepest + 1; d++) {
    const here = system.components.filter((c) => (depth.get(c.id) ?? deepest + 1) === d);
    for (let i = 0; i < here.length; i += 2) all.push(here.slice(i, i + 2));
  }
  return all;
}

/** Puts items on lines of about this many characters, never breaking one item. */
function join(items: string[], most: number): string[] {
  const lines: string[] = [];
  for (const item of items) {
    const last = lines[lines.length - 1];
    if (last !== undefined && last.length + item.length + 2 <= most) lines[lines.length - 1] = `${last}, ${item}`;
    else lines.push(item);
  }
  return lines;
}

function lines(design: Design, c: Component) {
  const counts = new Map<string, number>();
  for (const id of c.copies ?? []) counts.set(id, (counts.get(id) ?? 0) + 1);
  const zones = [...counts].map(([id, n]) => `${design.zones.find((z) => z.id === id)?.name ?? id}${n > 1 ? ` ×${n}` : ""}`);
  return [
    ...join(zones, 20),
    ...(c.capacity ? [`${c.capacity}/s each`] : []),
    ...(c.autoscale ? ["adds copies"] : []),
    ...(c.failover ? [`${c.failover} failover`] : []),
    ...(c.replication && (c.copies?.length ?? 0) > 1 ? [`${c.replication} copies`] : []),
  ];
}

type Box = { c: Component; x: number; y: number; h: number; row: number; name: string[]; about: string[] };

export function Diagram({ design, system, original }: { design: Design; system: System; original: System }) {
  const boxes = new Map<string, Box>();
  const tops: number[] = [];
  const bottoms: number[] = [];
  let y = 4;
  rows(design, system).forEach((row, at) => {
    const sized = row.map((c) => {
      const name = wrap(c.name, 18);
      const about = lines(design, c);
      return { c, name, about, h: 14 + (name.length + 1 + about.length + (componentMark(original, c) ? 1 : 0)) * LINE };
    });
    const h = Math.max(...sized.map((one) => one.h));
    sized.forEach((one, i) => {
      const x = row.length === 1 ? (WIDTH - BOX) / 2 : GUTTER + i * (BOX + GAP);
      boxes.set(one.c.id, { ...one, x, y, h, row: at });
    });
    tops[at] = y;
    bottoms[at] = y + h;
    y += h + BETWEEN;
  });
  const height = y - BETWEEN + 4;

  // A line to a box that is not on the next row goes round by the nearer side.
  const round = (a: Box, b: Box) => (b.row === a.row + 1 ? undefined : a.x + b.x + BOX < WIDTH ? GUTTER / 2 : WIDTH - GUTTER / 2);
  // Lines into one box arrive side by side, and so do lines out of one, in the
  // order of where they go to or come from, so that they cross as little as may be.
  const spread = (own: Box, other: Box, others: Box[]) => {
    const towards = (b: Box) => round(own, b) ?? b.x + BOX / 2;
    const sorted = [...others].sort((a, b) => towards(a) - towards(b));
    return (sorted.indexOf(other) - (sorted.length - 1) / 2) * 22;
  };
  const edges = system.connections.flatMap((c, index) => {
    const from = boxes.get(c.from);
    const to = boxes.get(c.to);
    if (!from || !to) return [];
    const out = system.connections.filter((one) => one.from === c.from).flatMap((one) => boxes.get(one.to) ?? []);
    const into = system.connections.filter((one) => one.to === c.to).flatMap((one) => boxes.get(one.from) ?? []);
    const x1 = from.x + BOX / 2 + spread(from, to, out);
    const x2 = to.x + BOX / 2 + spread(to, from, into);
    const side = round(from, to);
    let points: [number, number][] = [[x1, from.y + from.h], [x2, to.y]];
    // A number sits well below the level at which other lines turn aside.
    let badge: [number, number] = [x1 + (x2 - x1) * 0.6, points[0][1] + (to.y - points[0][1]) * 0.6];
    if (side !== undefined) {
      const under = bottoms[from.row] + TURN;
      const over = tops[to.row] - TURN;
      points = [[x1, from.y + from.h], [x1, under], [side, under], [side, over], [x2, over], [x2, to.y]];
      badge = [side, (under + over) / 2];
    }
    return [{ c, number: index + 1, points, badge, mark: connectionMark(original, c) }];
  });

  return (
    <svg className="diagram" viewBox={`0 0 ${WIDTH} ${height}`} role="img" aria-label={`Diagram of the design: ${system.components.length} components and ${system.connections.length} connections, the same as listed here and in the table.`}>
      <defs>
        <marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="9" markerHeight="9" markerUnits="userSpaceOnUse" orient="auto">
          <path d="M0 0L10 5L0 10z" />
        </marker>
      </defs>
      {edges.map((edge) => (
        <polyline key={`${edge.c.from}-${edge.c.to}`} className={`edge${edge.c.waits ? "" : " is-free"}${edge.mark ? " is-marked" : ""}`} points={edge.points.map((p) => p.join(",")).join(" ")} markerEnd="url(#arrow)" />
      ))}
      {[...boxes.values()].map(({ c, x, y, h, name, about }) => {
        const mark = componentMark(original, c);
        return (
          <g key={c.id} className={mark ? "box is-marked" : "box"}>
            <rect x={x} y={y} width={BOX} height={h} rx="4" />
            {name.map((text, i) => <text key={i} className="box-name" x={x + 10} y={y + 20 + i * LINE}>{text}</text>)}
            <text className="box-kind" x={x + 10} y={y + 20 + name.length * LINE}>{KIND[c.kind]}</text>
            {about.map((text, i) => <text key={i} x={x + 10} y={y + 20 + (name.length + 1 + i) * LINE}>{text}</text>)}
            {mark && <text className="box-mark" x={x + 10} y={y + 20 + (name.length + 1 + about.length) * LINE}>{mark}</text>}
          </g>
        );
      })}
      {edges.map((edge) => (
        <g key={edge.number} className={edge.mark ? "badge is-marked" : "badge"}>
          <circle cx={edge.badge[0]} cy={edge.badge[1]} r="10" />
          <text x={edge.badge[0]} y={edge.badge[1] + 4.5}>{edge.number}</text>
        </g>
      ))}
    </svg>
  );
}
