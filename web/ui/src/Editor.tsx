import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { bracketMatching, HighlightStyle, indentUnit, StreamLanguage, syntaxHighlighting, type StreamParser } from "@codemirror/language";
import { dockerFile } from "@codemirror/legacy-modes/mode/dockerfile";
import { go } from "@codemirror/legacy-modes/mode/go";
import { javascript, json } from "@codemirror/legacy-modes/mode/javascript";
import { nginx } from "@codemirror/legacy-modes/mode/nginx";
import { properties } from "@codemirror/legacy-modes/mode/properties";
import { python } from "@codemirror/legacy-modes/mode/python";
import { shell } from "@codemirror/legacy-modes/mode/shell";
import { standardSQL } from "@codemirror/legacy-modes/mode/sql";
import { yaml } from "@codemirror/legacy-modes/mode/yaml";
import { highlightSelectionMatches, search, searchKeymap } from "@codemirror/search";
import { EditorState } from "@codemirror/state";
import { drawSelection, EditorView, highlightActiveLine, highlightActiveLineGutter, keymap, lineNumbers } from "@codemirror/view";
import { tags } from "@lezer/highlight";
import { useEffect, useRef } from "react";

/** The colouring for a file, or none for a kind the labs rarely have. */
function language(path: string, text: string): StreamParser<unknown> | undefined {
  const name = path.slice(path.lastIndexOf("/") + 1);
  if (/(^|\.)Dockerfile$|^Dockerfile\./.test(name)) return dockerFile;
  const kind = name.slice(name.lastIndexOf(".") + 1);
  // A .conf file is nginx when it has blocks, and key and value lines otherwise.
  if (kind === "conf") return /^[^#\n]*\{\s*$/m.test(text) ? nginx : properties;
  const found = ({ py: python, sh: shell, yaml, yml: yaml, go, js: javascript, json, sql: standardSQL, ini: properties, cfg: properties } as Record<string, StreamParser<unknown>>)[kind];
  if (found) return found;
  return /^#!.*\b(sh|bash)\b/.test(text) ? shell : /^#!.*python/.test(text) ? python : undefined;
}

const colours = HighlightStyle.define([
  { tag: [tags.keyword, tags.operatorKeyword], color: "#ffc72c" },
  { tag: [tags.string, tags.special(tags.string)], color: "#a9d8b8" },
  { tag: tags.comment, color: "#8ea2ab", fontStyle: "italic" },
  { tag: [tags.number, tags.atom, tags.bool], color: "#f0b48c" },
  { tag: [tags.variableName, tags.propertyName, tags.attributeName, tags.definition(tags.variableName)], color: "#8fb9c6" },
  { tag: [tags.typeName, tags.className, tags.standard(tags.name)], color: "#cdb8ee" },
]);

const theme = EditorView.theme(
  {
    "&": { height: "100%", backgroundColor: "#101a20", color: "#dce6e9", fontSize: "0.8125rem" },
    ".cm-scroller": { fontFamily: "var(--mono)", lineHeight: "1.65" },
    ".cm-content": { caretColor: "#ffc72c" },
    ".cm-cursor": { borderLeftColor: "#ffc72c", borderLeftWidth: "2px" },
    ".cm-gutters": { backgroundColor: "#101a20", color: "#8ea2ab", border: "none" },
    ".cm-activeLine": { backgroundColor: "#17262f80" },
    ".cm-activeLineGutter": { backgroundColor: "#17262f", color: "#dce6e9" },
    "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground": { backgroundColor: "#2f4d5c" },
    ".cm-searchMatch": { backgroundColor: "#5a4a12" },
    ".cm-searchMatch-selected": { backgroundColor: "#8a6f10" },
    ".cm-panels": { backgroundColor: "#17242c", color: "#dce6e9", borderColor: "#3a4e58" },
    ".cm-panel input, .cm-panel button": { font: "inherit" },
    ".cm-textfield": { backgroundColor: "#101a20", color: "#fff", border: "1px solid #8a9ba3" },
    ".cm-button": { backgroundImage: "none", backgroundColor: "#dce6e9", color: "#17242c", border: "1px solid #8a9ba3" },
  },
  { dark: true },
);

/** A text editor with line numbers, search and colours. Its document follows `value`. */
export function Editor({ path, value, onChange, onSave }: { path: string; value: string; onChange: (text: string) => void; onSave: () => void }) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView>(null);
  const latest = useRef({ onChange, onSave });
  latest.current = { onChange, onSave };

  useEffect(() => {
    const mode = language(path, value);
    // A file from Windows keeps its line endings.
    const ending = value.includes("\r\n") ? "\r\n" : "\n";
    const editor = new EditorView({
      parent: host.current!,
      state: EditorState.create({
        doc: value,
        extensions: [
          EditorState.lineSeparator.of(ending),
          lineNumbers(),
          highlightActiveLine(),
          highlightActiveLineGutter(),
          drawSelection(),
          history(),
          bracketMatching(),
          highlightSelectionMatches(),
          search({ top: true }),
          syntaxHighlighting(colours),
          mode ? StreamLanguage.define(mode) : [],
          indentUnit.of(/\.(ya?ml|js|json)$/.test(path) ? "  " : /\.go$/.test(path) ? "\t" : "    "),
          EditorState.tabSize.of(4),
          // Escape, then Tab, moves the focus out, so Tab may indent.
          keymap.of([{ key: "Mod-s", preventDefault: true, run: () => (latest.current.onSave(), true) }, ...searchKeymap, ...historyKeymap, ...defaultKeymap, indentWithTab]),
          EditorView.contentAttributes.of({ "aria-label": path, spellcheck: "false", autocapitalize: "off", tabindex: "0" }),
          EditorView.updateListener.of((update) => {
            if (update.docChanged) latest.current.onChange(update.state.sliceDoc());
          }),
          theme,
        ],
      }),
    });
    view.current = editor;
    return () => editor.destroy();
  }, [path]);

  // A reload from disk replaces the text. Typing does not come back through here.
  useEffect(() => {
    const editor = view.current;
    if (editor && editor.state.sliceDoc() !== value) editor.dispatch({ changes: { from: 0, to: editor.state.doc.length, insert: value } });
  }, [value]);

  return <div className="editor" ref={host} />;
}
