import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "../../src/ui/Button";
import { get, put, Refused, why, type File } from "./api";

/** An opened file: what was on disk then, and what the learner has made of it. */
type Buffer = { base: string; hash: string; text: string; disk?: File | null };

// Opened files are kept here, by lab, and not in the component. Going to the list
// of labs or to another lab loses no edit, and leaving the page asks first.
const held = new Map<string, Record<string, Buffer>>();
const edited = (buffers: Record<string, Buffer>) => Object.keys(buffers).filter((name) => buffers[name].text !== buffers[name].base);
window.addEventListener("beforeunload", (event) => {
  if ([...held.values()].some((buffers) => edited(buffers).length > 0)) event.preventDefault();
});

/** Drops a lab's opened files, for when a reset replaces them. */
export const forget = (lab: string) => void held.delete(lab);

export function Files({ lab, workspace, shown, tick, onDirty }: { lab: string; workspace: string; shown: boolean; tick: number; onDirty: (names: string[]) => void }) {
  const [names, setNames] = useState<string[]>([]);
  const [name, setName] = useState("");
  const [buffers, setBuffers] = useState<Record<string, Buffer>>(() => held.get(lab) ?? {});
  useLayoutEffect(() => void held.set(lab, buffers), [buffers]);
  const [said, setSaid] = useState("");
  const latest = useRef({ name, buffers });
  latest.current = { name, buffers };

  const buffer = buffers[name];
  const dirty = edited(buffers);
  useEffect(() => onDirty(dirty), [dirty.join("\n")]);

  const set = (path: string, change: Partial<Buffer>) => setBuffers((before) => ({ ...before, [path]: { ...before[path], ...change } }));
  const read = (path: string) => get<File>(`/api/file?path=${encodeURIComponent(path)}`);
  const load = useCallback(async (path: string) => {
    try {
      const found = await read(path);
      setBuffers((before) => ({ ...before, [path]: { base: found.content, hash: found.hash, text: found.content } }));
      setSaid("");
    } catch (caught) {
      setSaid(why(caught));
    }
  }, []);

  const open = (path: string) => {
    setName(path);
    setSaid("");
    if (!latest.current.buffers[path]) void load(path);
  };

  // List the files again, and see whether the open one changed on disk.
  useEffect(() => {
    if (!shown) return;
    void (async () => {
      try {
        const found = (await get<{ files: string[] }>("/api/files")).files;
        setNames(found);
        const { name, buffers } = latest.current;
        if (!name) {
          if (found.length > 0) open(found[0]);
          return;
        }
        const held = buffers[name];
        if (!held) return;
        const disk = await read(name).catch((caught) => (caught instanceof Refused && caught.status === 404 ? null : undefined));
        if (disk !== undefined) set(name, { disk: disk?.hash === held.hash ? undefined : disk });
      } catch (caught) {
        setSaid(why(caught));
      }
    })();
  }, [shown, tick, name]);

  const save = async () => {
    if (!buffer) return;
    const text = buffer.text;
    try {
      const { hash } = await put<{ hash: string }>("/api/file", { path: name, content: text, base: buffer.hash });
      set(name, { base: text, hash, disk: undefined });
      setSaid(`Saved ${name}.`);
    } catch (caught) {
      if (caught instanceof Refused && caught.body.changed) set(name, { disk: await read(name).catch(() => null) });
      else setSaid(why(caught));
    }
  };

  return (
    <div className="files">
      <div className="tool-row">
        <div className="pick-one">
          <label htmlFor="open-file">File</label>
          <select id="open-file" value={name} onChange={(event) => open(event.target.value)}>
            {names.map((one) => <option key={one} value={one}>{one}{dirty.includes(one) ? " (unsaved)" : ""}</option>)}
          </select>
        </div>
        <span role="status">{buffer && buffer.text !== buffer.base ? "Not saved yet" : said}</span>
        <Button disabled={!buffer || buffer.text === buffer.base} onClick={() => void save()}>Save</Button>
      </div>
      {buffer?.disk === null && (
        <div className="problem" role="alert">
          <strong>This file is no longer on disk.</strong>
          <p>Save to write your version there again.</p>
          <Button onClick={() => set(name, { disk: undefined, hash: "", base: "" })}>Keep my version</Button>
        </div>
      )}
      {buffer?.disk && (
        <div className="problem" role="alert">
          <strong>This file changed on disk after you opened it.</strong>
          <p>Nothing has been overwritten. Reload it to see what is there now, or keep your version and save it.</p>
          <div className="buttons">
            <Button onClick={() => void load(name)}>{buffer.text === buffer.base ? "Reload it" : "Reload it and lose my edits"}</Button>
            {/* Their version now counts as changed from what is on disk, so Save writes it. */}
            <Button tone="secondary" onClick={() => set(name, { base: buffer.disk!.content, hash: buffer.disk!.hash, disk: undefined })}>Keep my version</Button>
          </div>
        </div>
      )}
      {buffer ? (
        <textarea
          className="editor"
          aria-label={name}
          value={buffer.text}
          spellCheck={false}
          autoCapitalize="off"
          autoComplete="off"
          wrap="off"
          onChange={(event) => set(name, { text: event.target.value })}
          onKeyDown={(event) => {
            if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
              event.preventDefault();
              void save();
            }
          }}
        />
      ) : (
        <p className="desk-empty tool-row">{said || (names.length === 0 ? "There are no files yet." : "Loading the file.")}</p>
      )}
      <p className="desk-note">Your files are in <code>{workspace}</code>.</p>
    </div>
  );
}
