import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import { useEffect, useReducer, useRef, useState } from "react";
import { Button } from "../../src/ui/Button";

type Shell = { id: number; service: string; host: HTMLDivElement; term: Terminal; fit: FitAddon; socket?: WebSocket; ended: boolean };

// Open shells are kept here, by lab, and not in the component. Going to the list
// of labs keeps them. Closing the browser tab closes their sockets, and the
// server then ends each shell.
const held = new Map<string, Shell[]>();
const chosen = new Map<string, number>();
let made = 0;

const end = (shell: Shell) => {
  shell.socket?.close();
  shell.term.dispose();
  shell.host.remove();
};

/** Ends every shell of a lab, for when a reset replaces its containers. */
export function closeShells(lab: string) {
  held.get(lab)?.forEach(end);
  held.delete(lab);
}

const theme = { background: "#101a20", foreground: "#dce6e9", cursor: "#ffc72c", selectionBackground: "#2f4d5c" };

function create(service: string, leave: () => void, changed: () => void): Shell {
  const host = document.createElement("div");
  host.className = "shell";
  const term = new Terminal({ fontFamily: '"Commit Mono", ui-monospace, monospace', fontSize: 13, lineHeight: 1.25, cursorBlink: true, scrollback: 5000, theme });
  const fit = new FitAddon();
  term.loadAddon(fit);
  const shell: Shell = { id: ++made, service, host, term, fit, ended: false };
  const send = (data: string | Uint8Array<ArrayBuffer>) => shell.socket?.readyState === WebSocket.OPEN && shell.socket.send(data);
  // What is typed or pasted while the connection opens is kept, and sent in order.
  const early: Uint8Array<ArrayBuffer>[] = [];
  const type = (data: Uint8Array<ArrayBuffer>) => (shell.socket?.readyState === WebSocket.CONNECTING ? void early.push(data) : void send(data));
  term.onData((data) => type(new TextEncoder().encode(data)));
  term.onBinary((data) => type(Uint8Array.from(data, (c) => c.charCodeAt(0))));
  term.onResize(({ cols, rows }) => void send(JSON.stringify({ cols, rows })));
  term.attachCustomKeyEventHandler((event) => {
    if (!event.ctrlKey || !event.shiftKey) return true;
    // The terminal takes Tab, so a keyboard user needs another way out.
    if (event.key === "Enter") {
      if (event.type === "keydown") leave();
      event.preventDefault();
      return false;
    }
    if (event.code === "KeyC") {
      if (event.type === "keydown" && term.hasSelection()) void navigator.clipboard.writeText(term.getSelection());
      event.preventDefault(); // Not the browser's inspector.
      return false;
    }
    // The browser pastes by itself when the terminal leaves the keys alone.
    return event.code !== "KeyV";
  });

  shell.socket = new WebSocket(`ws://${location.host}/api/terminal?service=${encodeURIComponent(service)}`);
  shell.socket.binaryType = "arraybuffer";
  let opened = false;
  shell.socket.onopen = () => {
    opened = true;
    void send(JSON.stringify({ cols: term.cols, rows: term.rows }));
    early.splice(0).forEach(send); // After the size, so that the first command sees it.
  };
  shell.socket.onmessage = (event) => term.write(new Uint8Array(event.data as ArrayBuffer));
  shell.socket.onclose = () => {
    shell.ended = true;
    term.write(opened ? "\r\n[The shell ended.]\r\n" : `\r\n[No shell could be opened in ${service}. Is the lab running?]\r\n`);
    changed();
  };
  return shell;
}

export function Terminals({ lab, services, preferred, shown, running }: { lab: string; services: string[]; preferred: string; shown: boolean; running: boolean }) {
  const [, redraw] = useReducer((n: number) => n + 1, 0);
  const [service, setService] = useState(preferred);
  const area = useRef<HTMLDivElement>(null);
  const toolbar = useRef<HTMLSelectElement>(null);
  const shells = held.get(lab) ?? [];
  const current = shells.find((one) => one.id === chosen.get(lab)) ?? shells[0];

  const open = async (name: string, focus: boolean) => {
    // The terminal measures its letters, so their font must be there first.
    await document.fonts.load('13px "Commit Mono"').catch(() => {});
    const shell = create(name, () => toolbar.current?.focus(), redraw);
    held.set(lab, [...(held.get(lab) ?? []), shell]);
    chosen.set(lab, shell.id);
    redraw();
    if (focus) requestAnimationFrame(() => shell.term.focus());
  };

  // The first visit to the tab opens a shell where the lab says to work.
  const opening = useRef(false);
  useEffect(() => {
    if (shown && running && shells.length === 0 && !opening.current) {
      opening.current = true;
      void open(preferred, false).finally(() => (opening.current = false));
    }
  }, [shown, running, shells.length]);

  // Show the chosen shell, and keep its size that of the space it has.
  useEffect(() => {
    const place = area.current;
    if (!place || !current || !shown) return;
    place.replaceChildren(current.host);
    if (!current.term.element) current.term.open(current.host);
    const fit = () => place.clientWidth > 0 && place.clientHeight > 0 && current.fit.fit();
    fit();
    const watch = new ResizeObserver(fit);
    watch.observe(place);
    return () => watch.disconnect();
  }, [current?.id, shown]);

  const close = (shell: Shell) => {
    end(shell);
    held.set(lab, shells.filter((one) => one !== shell));
    redraw();
    toolbar.current?.focus();
  };

  return (
    <div className="terminals">
      <div className="desk-head repeats-list">
        <div>
          <h2>Terminal</h2>
          <p>A shell in the running system.</p>
        </div>
        <div className="desk-tools">
          <label className="pick-one">Service
            <select id="shell-service" ref={toolbar} value={service} onChange={(event) => setService(event.target.value)}>
              {(services.length > 0 ? services : [preferred]).map((one) => <option key={one} value={one}>{one}</option>)}
            </select>
          </label>
          <Button disabled={!running} onClick={() => void open(service, true)}>New terminal</Button>
        </div>
      </div>
      {shells.length > 0 && (
        <ul className="shell-list" aria-label="Open terminals">
          {shells.map((shell, i) => (
            <li key={shell.id}>
              <button type="button" aria-current={shell === current ? "true" : undefined} onClick={() => { chosen.set(lab, shell.id); redraw(); requestAnimationFrame(() => shell.term.focus()); }}>
                {shell.service} {i + 1}{shell.ended ? " (ended)" : ""}
              </button>
              <button type="button" aria-label={`Close terminal ${shell.service} ${i + 1}`} onClick={() => close(shell)}>×</button>
            </li>
          ))}
        </ul>
      )}
      {current ? <div className="shell-area" ref={area} /> : <p className="desk-empty tool-row">{running ? "No terminal is open." : "Start the lab to open a terminal."}</p>}
      <p className="desk-note">Leave the terminal with <kbd>Ctrl+Shift+Enter</kbd>. Copy with <kbd>Ctrl+Shift+C</kbd> and paste with <kbd>Ctrl+Shift+V</kbd>, or <kbd>⌘C</kbd> and <kbd>⌘V</kbd> on a Mac.</p>
    </div>
  );
}
