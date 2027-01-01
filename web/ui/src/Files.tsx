import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "../../src/ui/Button";
import { get, put, Refused, why, type File } from "./api";
import { Editor } from "./Editor";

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

export function Files({ lab, workspace, name, shown, tick, onNames, onDirty }: {
  lab: string;
  workspace: string;
  name: string; // The file chosen in the side list, or "" before one is.
  shown: boolean;
  tick: number;
  onNames: (names: string[]) => void;
  onDirty: (names: string[]) => void;
}) {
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

  // The side list shows the files there are now.
  useEffect(() => {
    get<{ files: string[] }>("/api/files").then((found) => onNames(found.files), (caught) => setSaid(why(caught)));
  }, [tick]);

  // Open the chosen file, or see whether it changed on disk.
  useEffect(() => {
    setSaid("");
  }, [name]);
  useEffect(() => {
    if (!shown || !name) return;
    const held = latest.current.buffers[name];
    if (!held) return void load(name);
    void (async () => {
      try {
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
      <div className="desk-head">
        <div>
          <h2><code>{name}</code></h2>
          <p role="status">{buffer && buffer.text !== buffer.base ? "Not saved yet" : said}</p>
        </div>
        <div className="desk-tools">
          <Button disabled={!buffer || buffer.text === buffer.base} onClick={() => void save()}>Save</Button>
        </div>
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
        <Editor key={`${name} ${buffer.text.includes("\r\n")}`} path={name} value={buffer.text} onChange={(text) => set(name, { text })} onSave={() => void save()} />
      ) : (
        <p className="desk-empty tool-row">{said || (name ? "Loading the file." : "Choose a file in the list.")}</p>
      )}
      <p className="desk-note">Your files are in <code>{workspace}</code>. Search with <kbd>Ctrl+F</kbd>. Leave the editor with <kbd>Escape</kbd>, then <kbd>Tab</kbd>.</p>
    </div>
  );
}
