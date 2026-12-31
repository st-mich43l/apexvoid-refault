// What the learner has done on this site, kept in their own browser and nowhere
// else. The pages keep working when storage is blocked, full or unreadable.
import type { Progress } from "./case/rules.ts";
import type { Interview } from "./interview/rules.ts";

export const KEY = "refault.practice";
const ASIDE = `${KEY}.aside`;

export type Data = { version: 1; interviews: Interview[]; cases: Record<string, Progress> };

const empty = (): Data => ({ version: 1, interviews: [], cases: {} });

const isObject = (value: unknown): value is Record<string, unknown> => typeof value === "object" && value !== null && !Array.isArray(value);

function validInterview(value: unknown): boolean {
  return (
    isObject(value) && typeof value.id === "number" && typeof value.level === "string" && typeof value.round === "string" &&
    isObject(value.clock) && typeof value.clock.limit === "number" && typeof value.clock.used === "number" &&
    Array.isArray(value.questions) && value.questions.every((q) => isObject(q) && typeof q.id === "string" && Array.isArray(q.followUps)) &&
    typeof value.next === "number" && isObject(value.answers) && typeof value.opening === "string" && Array.isArray(value.numbers) &&
    Object.values(value.answers).every((a) => isObject(a) && typeof a.text === "string" && Array.isArray(a.followUps))
  );
}

function validCase(value: unknown): boolean {
  return (
    isObject(value) && typeof value.prediction === "string" && typeof value.confidence === "string" &&
    typeof value.hintsUsed === "number" && typeof value.solutionShown === "boolean" &&
    Array.isArray(value.opened) && value.opened.every((id) => typeof id === "string") && isObject(value.answers) &&
    Object.values(value.answers).every((a) =>
      isObject(a) && typeof a.attempts === "number" && typeof a.solved === "boolean" && typeof a.revealed === "boolean" &&
      typeof a.value === "string" && typeof a.first === "string")
  );
}

/** The saved data, or nothing when this version of the site cannot use it. */
export function parse(text: string): Data | undefined {
  try {
    const data: unknown = JSON.parse(text);
    if (!isObject(data) || data.version !== 1 || !isObject(data.cases) || !Object.values(data.cases).every(validCase)) return undefined;
    if (!Array.isArray(data.interviews) || !data.interviews.every(validInterview)) return undefined;
    return data as Data;
  } catch {
    return undefined;
  }
}

export function createStore(storage: () => Storage) {
  let memory: Data | undefined; // Set once the browser refuses to store anything.
  let cache: Data | undefined;
  const listeners = new Set<() => void>();
  const changed = () => listeners.forEach((listener) => listener());

  function read(): Data {
    if (memory) return memory;
    try {
      const text = storage().getItem(KEY);
      if (text === null) return empty();
      const data = parse(text);
      if (data) return data;
      // Never throw away what somebody wrote: keep it where it can be fetched.
      let n = 1;
      while (storage().getItem(`${ASIDE}-${n}`) !== null) n++;
      storage().setItem(`${ASIDE}-${n}`, text);
      storage().setItem(KEY, JSON.stringify(empty()));
      return empty();
    } catch {
      return (memory = empty());
    }
  }

  function asideKeys(): string[] {
    const keys: string[] = [];
    for (let i = 0; i < storage().length; i++) {
      const key = storage().key(i);
      if (key?.startsWith(ASIDE)) keys.push(key);
    }
    return keys.sort();
  }

  return {
    /** The same object until something changes, as React needs. */
    get: (): Data => (cache ??= read()),
    /** Reads again before writing, so that another tab's work is kept. */
    update(edit: (data: Data) => void) {
      const data = structuredClone(read());
      edit(data);
      if (memory) memory = data;
      else {
        try {
          storage().setItem(KEY, JSON.stringify(data));
        } catch {
          memory = data;
        }
      }
      cache = data;
      changed();
    },
    /** Whether the browser refuses to keep anything. */
    blocked(): boolean {
      cache ??= read();
      return memory !== undefined;
    },
    /** Saved data that could not be read, as it was. */
    aside(): string[] {
      try {
        return asideKeys().map((key) => storage().getItem(key) ?? "");
      } catch {
        return [];
      }
    },
    clear() {
      try {
        for (const key of [KEY, ...asideKeys()]) storage().removeItem(key);
      } catch {
        // Nothing was stored.
      }
      if (memory) memory = empty();
      cache = undefined;
      changed();
    },
    /** Another tab changed the data. */
    refresh() {
      cache = undefined;
      changed();
    },
    subscribe(listener: () => void) {
      listeners.add(listener);
      return () => void listeners.delete(listener);
    },
  };
}
