// A design in words, for the tables and the diagram. The wording follows
// `refault drill show`.

import type { Component, Connection, Design, System } from "./model.ts";

export const KIND: Record<Component["kind"], string> = { service: "service", database: "database", queue: "queue", cache: "cache", balancer: "load balancer", external: "external service" };

/** Where the copies are, and how the component behaves. */
export function aboutComponent(design: Design, c: Component): string[] {
  const zones = (c.copies ?? []).map((id) => design.zones.find((z) => z.id === id)?.name ?? id);
  const about: string[] = [];
  if (zones.length > 0) about.push(`${zones.length > 1 ? "copies" : "copy"} in ${zones.join(", ")}`);
  if (c.capacity) about.push(`${c.capacity} requests a second each`);
  if (c.autoscale) about.push("adds copies by itself");
  if (c.failover) about.push(`${c.failover} failover`);
  if (c.replication && zones.length > 1) about.push(`${c.replication === "sync" ? "synchronous" : "asynchronous"} replication`);
  return about;
}

export function aboutConnection(c: Connection): string[] {
  const about = [
    c.ack ? `delivers work, which is marked done ${c.ack} it is carried out`
      : !c.waits ? "the caller does not wait for the answer"
        : c.timeout ? `waits up to ${c.timeout} seconds` : "waits with no time limit",
  ];
  if (c.retries) about.push(`tries ${1 + c.retries} times`);
  if (!c.ack) about.push(c.safe ? "safe to repeat" : "a repeat is done again");
  return about;
}

export type Mark = "new" | "changed" | "removed" | undefined;

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

export const componentMark = (original: System, c: Component): Mark => {
  const before = original.components.find((one) => one.id === c.id);
  if (!before) return "new";
  return same([before.copies, !!before.autoscale, before.failover, before.replication], [c.copies, !!c.autoscale, c.failover, c.replication]) ? undefined : "changed";
};

export const connectionMark = (original: System, c: Connection): Mark => {
  const before = original.connections.find((one) => one.from === c.from && one.to === c.to);
  if (!before) return "new";
  return same(aboutConnection(before), aboutConnection(c)) ? undefined : "changed";
};
