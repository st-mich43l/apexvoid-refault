// The website's copy of the model that architecture drills are marked on.
// internal/drill/model is the reference, and both are tested against
// internal/drill/testdata/web.json: a change there has to be made here too.

export type Zone = { id: string; name: string };
export type Kind = "service" | "database" | "queue" | "cache" | "balancer" | "external";
export type Component = {
  id: string;
  name: string;
  kind: Kind;
  copies?: string[]; // The zone of each copy. The first is the one in charge.
  capacity?: number;
  autoscale?: boolean;
  failover?: "automatic" | "manual";
  replication?: "sync" | "async";
};
export type Connection = { from: string; to: string; waits?: boolean; timeout?: number; retries?: number; safe?: boolean; ack?: "before" | "after" };
export type Work = { target: string; name: string };
export type Change = {
  id: string;
  text: string;
  cost: number;
  needs?: string[];
  add?: Component[];
  set?: { id: string; copies?: string[]; addCopies?: string[]; autoscale?: boolean; failover?: Component["failover"]; replication?: Component["replication"] }[];
  connect?: Connection[];
  disconnect?: { from: string; to: string }[];
  update?: { from?: string; to: string; waits?: boolean; timeout?: number; retries?: number; safe?: boolean; ack?: Connection["ack"] }[];
};
export type Event = { lose?: string; slow?: string; seconds?: number; down?: string; dies?: string; twice?: string; traffic?: number };
export type Scenario = { id: string; title: string; events: Event[] };
export type Design = {
  zones: Zone[];
  entry: string;
  request: string;
  patience: number;
  load: number;
  components: Component[];
  connections: Connection[];
  work: Work[];
  requirements: string[];
  budget: number;
  changes: Change[];
  scenarios: Scenario[];
};

export type System = { components: Component[]; connections: Connection[] };
export type Step = { rule: number; text: string };
export type Outcome = { id: string; title: string; works: boolean; lost: boolean; twice: boolean; steps: Step[] };

export const passed = (outcome: Outcome) => outcome.works && !outcome.lost && !outcome.twice;

export const cost = (design: Design, chosen: string[]) => design.changes.reduce((total, change) => total + (chosen.includes(change.id) ? change.cost : 0), 0);

/** The chosen changes but one, and but those that need it. */
export function without(design: Design, chosen: string[], id: string): string[] {
  const gone = new Set([id]);
  for (let pass = 0; pass < design.changes.length; pass++) {
    for (const change of design.changes) if (change.needs?.some((need) => gone.has(need))) gone.add(change.id);
  }
  return chosen.filter((one) => !gone.has(one));
}

/** Makes the chosen changes, in the order the design lists them. */
export function apply(design: Design, chosen: string[]): System {
  const components: Component[] = design.components.map((c) => ({ ...c, copies: [...(c.copies ?? [])] }));
  let connections: Connection[] = design.connections.map((c) => ({ ...c }));
  const changes = design.changes.filter((change) => chosen.includes(change.id));
  const linked = (from: string, to: string) => connections.some((c) => c.from === from && c.to === to);
  // What is added first, then what is changed: a change may name either.
  for (const change of changes) {
    for (const added of change.add ?? []) {
      if (!components.some((c) => c.id === added.id)) components.push({ ...added, copies: [...(added.copies ?? [])] });
    }
    for (const link of change.connect ?? []) if (!linked(link.from, link.to)) connections.push({ ...link });
  }
  const patches = changes.flatMap((change) => change.set ?? []);
  const patch = (edit: (p: (typeof patches)[number], c: Component) => void) => {
    for (const p of patches) for (const c of components) if (c.id === p.id) edit(p, c);
  };
  patch((p, c) => {
    if (p.copies) c.copies = [...p.copies];
  });
  patch((p, c) => {
    c.copies!.push(...(p.addCopies ?? []));
    if (p.autoscale) c.autoscale = true;
    if (p.failover) c.failover = p.failover;
    if (p.replication) c.replication = p.replication;
  });
  for (const change of changes) {
    for (const gone of change.disconnect ?? []) connections = connections.filter((c) => c.from !== gone.from || c.to !== gone.to);
    for (const p of change.update ?? []) {
      for (const c of connections) {
        if (c.to !== p.to || (p.from && c.from !== p.from)) continue;
        if (p.waits !== undefined) c.waits = p.waits;
        if (p.timeout !== undefined) c.timeout = p.timeout;
        if (p.retries !== undefined) c.retries = p.retries;
        if (p.safe !== undefined) c.safe = p.safe;
        if (p.ack) c.ack = p.ack;
      }
    }
  }
  return { components, connections };
}

/** Works out one scenario on the design with the chosen changes. */
export function evaluate(design: Design, chosen: string[], scenario: Scenario): Outcome {
  const system = apply(design, chosen);
  const outcome: Outcome = { id: scenario.id, title: scenario.title, works: true, lost: false, twice: false, steps: [] };
  const lost = new Set<string>(); // Zones.
  const slow = new Map<string, number>();
  const down = new Set<string>();
  const dies = new Set<string>();
  const twice = new Set<string>();
  const stopped = new Set<string>(); // Components that do not work.
  const stale = new Set<string>(); // Stores missing their newest writes.
  let traffic = 1;

  const say = (rule: number, text: string) => {
    if (!outcome.steps.some((s) => s.rule === rule && s.text === text)) outcome.steps.push({ rule, text });
  };
  const component = (id: string) => system.components.find((c) => c.id === id);
  const name = (id: string) => component(id)?.name ?? id;
  const zone = (id: string) => design.zones.find((z) => z.id === id)?.name ?? id;
  // The name of a component that only a change would add.
  const added = (id: string) => design.changes.flatMap((change) => change.add ?? []).find((c) => c.id === id)?.name ?? id;
  const left = (c: Component) => (c.copies ?? []).filter((z) => !lost.has(z));

  // Events.
  for (const e of scenario.events) {
    const named = (e.slow ?? "") + (e.down ?? "") + (e.dies ?? "") + (e.twice ?? "");
    if (named && !component(named)) say(0, `There is no ${added(named).toLowerCase()} in this design, so this changes nothing.`);
    if (e.lose) {
      lost.add(e.lose);
      say(0, `${zone(e.lose)} is lost.`);
    } else if (e.slow && component(e.slow)) {
      slow.set(e.slow, e.seconds!);
      say(0, `${name(e.slow)} takes ${e.seconds} seconds to answer.`);
    } else if (e.down && component(e.down)) {
      down.add(e.down);
      say(0, `${name(e.down)} is down.`);
    } else if (e.dies && component(e.dies)) {
      dies.add(e.dies);
      say(0, `${name(e.dies)} is restarted half way through its work.`);
    } else if (e.twice && component(e.twice)) {
      twice.add(e.twice);
      say(0, `The same message reaches ${name(e.twice)} twice.`);
    } else if (e.traffic) {
      traffic = e.traffic;
      say(0, `Traffic is ${e.traffic} times normal: ${e.traffic * design.load} requests a second.`);
    }
  }

  // What still works.
  for (const c of system.components) {
    if (c.kind === "external") {
      if (down.has(c.id)) stopped.add(c.id);
      continue;
    }
    const alive = left(c);
    if (alive.length === c.copies!.length) continue;
    if (alive.length === 0) {
      stopped.add(c.id);
      say(1, `Every copy of ${c.name} was there. It stops.`);
      continue;
    }
    if (c.kind !== "database" && c.kind !== "queue" && c.kind !== "balancer") continue;
    const moved = lost.has(c.copies![0]);
    const store = c.kind !== "balancer";
    if (moved && c.failover !== "automatic") {
      stopped.add(c.id);
      say(2, `${c.name} loses the copy in charge. No other takes over by itself, so it is down until somebody acts.`);
    } else if (store && c.replication === "sync" && alive.length < 2) {
      stopped.add(c.id);
      say(3, `${c.name} confirms a write only when a second copy has it, and no second copy is left. Writes wait.`);
    } else if (moved) {
      say(2, `${c.name} moves to its copy in ${zone(alive[0])}.`);
      if (store && c.replication !== "sync") stale.add(c.id);
    }
  }

  // How much more than its copies take a component gets.
  const over = (c: Component) => {
    const alive = left(c);
    if (!c.capacity || (c.autoscale && alive.length > 0)) return undefined;
    const takes = alive.length * c.capacity;
    const gets = design.load * traffic;
    return takes < gets ? { takes, gets } : undefined;
  };

  // Every call the customer waits for.
  const request = () => {
    const fail = (rule: number, text: string) => {
      outcome.works = false;
      say(rule, text);
    };
    const check = (c: Component) => {
      const too = over(c);
      if (too) fail(8, `${c.name} takes ${too.takes} requests a second with the copies it has, and gets ${too.gets}. Requests are refused.`);
    };
    const entry = component(design.entry);
    if (!entry || stopped.has(entry.id)) {
      fail(4, `Customers cannot reach ${name(design.entry)}.`);
      return;
    }
    check(entry);
    let held = 0;
    const seen = new Set([entry.id]);
    const follow = (from: Component) => {
      for (const call of system.connections) {
        const to = component(call.to);
        if (!to || call.from !== from.id || !call.waits || seen.has(to.id) || !outcome.works) continue;
        seen.add(to.id);
        if (stopped.has(to.id)) {
          fail(4, `${from.name} waits for ${to.name}, which is down.`);
          return;
        }
        const seconds = slow.get(to.id) ?? 0;
        if (seconds > 0) {
          if (call.timeout && seconds > call.timeout) {
            const tries = 1 + (call.retries ?? 0);
            fail(4, `${from.name} gives up on ${to.name} after ${call.timeout} seconds, ${tries === 1 ? "once" : `${tries} times over`}. No answer came.`);
            return;
          }
          held += seconds;
          if (held > design.patience) {
            fail(4, `${from.name} is held for ${seconds} seconds waiting for ${to.name}. A customer waits ${design.patience}.`);
            return;
          }
        }
        check(to);
        follow(to);
      }
    };
    follow(entry);
  };
  request();

  // The ways a request's work reaches a component.
  const routes = (target: string) => {
    const found: Connection[][] = [];
    const walk = (at: string, path: Connection[], seen: Set<string>) => {
      if (at === target) {
        found.push(path);
        return;
      }
      for (const c of system.connections) {
        if (component(c.to) && c.from === at && !seen.has(c.to)) walk(c.to, [...path, c], new Set(seen).add(c.to));
      }
    };
    walk(design.entry, [], new Set([design.entry]));
    return found;
  };

  // Follows the work along one route. Until a call that is not waited for, or a
  // delivery, the customer is still waiting and holds the work.
  const follow = (work: Work, route: Connection[]) => {
    let mode: "asked" | "inMemory" | "queued" = "asked";
    let holder: Component | undefined;
    let delivery: Connection | undefined;
    const lose = (rule: number, text: string) => {
      outcome.lost = true;
      say(rule, text);
    };
    let repeated = false;
    for (const call of route) {
      const from = component(call.from)!;
      const to = component(call.to)!;
      if (stale.has(to.id)) lose(3, `The newest writes had not reached the other copy of ${to.name}. Accepted orders are missing.`);
      if (from.kind === "queue" || from.kind === "database") {
        [mode, holder, delivery] = ["queued", to, call];
        if (stopped.has(to.id)) {
          say(6, `${to.name} is down. The work waits in ${from.name}.`);
          return;
        }
        if (twice.has(to.id)) repeated = true;
        if (dies.has(to.id)) {
          if (call.ack !== "after") {
            lose(6, `${to.name} had acknowledged the message before doing the work, so nobody has it after the restart.`);
            return;
          }
          repeated = true;
          say(6, `${to.name} had not acknowledged the message, so it is delivered again.`);
        }
        continue;
      }
      const seconds = slow.get(to.id) ?? 0;
      const late = seconds > 0 && !!call.timeout && seconds > call.timeout;
      if (mode === "asked" && call.waits) {
        if (late && call.retries) repeated = true; // Each attempt may have done its work.
        continue;
      }
      if (!call.waits && mode !== "inMemory") [mode, holder] = ["inMemory", from];
      const failed = stopped.has(to.id) || late || (!!over(to) && mode === "inMemory");
      if (mode === "inMemory" && (dies.has(holder!.id) || left(holder!).length < (holder!.copies?.length ?? 0))) {
        lose(5, `${holder!.name} had answered the customer and held ${work.name} only in memory. It is gone.`);
        return;
      }
      if (failed && mode === "queued" && delivery!.ack === "after") {
        say(6, `The call to ${to.name} fails. The message is not acknowledged, so it is tried again later.`);
        repeated = repeated || late; // It may have done its work all the same.
      } else if (failed && mode === "queued") {
        lose(6, `The call to ${to.name} fails, and ${holder!.name} had already acknowledged the message. Nothing tries again.`);
        return;
      } else if (failed) {
        lose(5, `The call to ${to.name} fails, and nothing keeps ${work.name} to try again.`);
        return;
      }
    }
    if (!repeated) return;
    const last = route[route.length - 1];
    if (last.safe) {
      say(7, `${name(last.to)} can be asked again: it sees that the work is done and does nothing more.`);
      return;
    }
    outcome.twice = true;
    say(7, `${name(last.to)} is asked again and cannot tell, so ${work.name} happens twice.`);
  };

  for (const work of design.work) {
    const found = routes(work.target);
    if (found.length === 0) {
      outcome.lost = true;
      say(0, `No connection leads to ${name(work.target)}, so ${work.name} never happens.`);
      continue;
    }
    for (const route of found) follow(work, route);
    // Two routes that both do the work do it twice.
    if (found.length > 1 && found.some((route) => !route[route.length - 1].safe)) {
      outcome.twice = true;
      say(7, `Two routes lead to ${name(work.target)}, so ${work.name} happens twice.`);
    }
  }

  if (passed(outcome)) {
    say(0, `${design.request} works. Nothing is lost or done twice.`);
  } else {
    const wrong = [!outcome.works && `${design.request} fails`, outcome.lost && "accepted work is lost", outcome.twice && "work is done twice"];
    const text = wrong.filter(Boolean).join(", and ");
    say(0, `${text[0].toUpperCase()}${text.slice(1)}.`);
  }
  return outcome;
}
