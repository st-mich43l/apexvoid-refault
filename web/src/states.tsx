// Every control in every state, on one page. It is served by `npm run dev` at
// /states.html and is not built into the website.
import "@fontsource-variable/archivo/wdth.css";
import "@fontsource/commit-mono/400.css";
import "./ui/tokens.css";
import "./ui/components.css";
import "./style.css";
import "./pages/practice.css";
import "./pages/case/case.css";
import "./pages/home.css";
import "../ui/src/ui.css";
import { StrictMode, useEffect, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import { Choices } from "./ui/Choices";
import { CommandBlock } from "./ui/CommandBlock";
import { Field } from "./ui/Field";
import { Panel } from "./ui/Panel";
import { Segmented } from "./ui/Segmented";
import { TextLink } from "./ui/TextLink";

// A pointer or a key cannot hold every control at once, so each rule for hover,
// pressed and focus is also given to [data-force~="..."].
const FORCED = [[":hover", "hover"], [":active", "active"], [":focus-visible", "focus"]] as const;

function force(group: CSSStyleSheet | CSSGroupingRule) {
  for (let i = group.cssRules.length - 1; i >= 0; i--) {
    const rule = group.cssRules[i];
    if (rule instanceof CSSStyleRule) {
      const forced = FORCED.reduce((selector, [pseudo, name]) => selector.replaceAll(pseudo, `[data-force~="${name}"]`), rule.selectorText);
      if (forced !== rule.selectorText) group.insertRule(`${forced} { ${rule.style.cssText} }`, i + 1);
    } else if (rule instanceof CSSGroupingRule) force(rule);
  }
}

const STATES = [["Rest", undefined], ["Hover", "hover"], ["Pressed", "active"], ["Focus", "focus"]] as const;
const none = () => {};

/** The control at rest, under a pointer, pressed and focused, then in its own states. */
function Row({ name, dark = false, control, more = [] }: { name: string; dark?: boolean; control: (force?: string) => ReactNode; more?: [string, ReactNode][] }) {
  const shown: [string, ReactNode][] = [...STATES.map(([label, state]) => [label, control(state)] as [string, ReactNode]), ...more];
  const examples = (
    <div style={{ display: "flex", flexWrap: "wrap", gap: 24, alignItems: "flex-end" }}>
      {shown.map(([label, node]) => (
        <div key={label} style={{ display: "grid", gap: 8, justifyItems: "start" }}>
          <small className="muted">{label}</small>
          {node}
        </div>
      ))}
    </div>
  );
  return (
    <section style={{ marginTop: 40 }}>
      <h3 style={{ marginBottom: 12 }}>{name}</h3>
      {dark ? <Panel tone="graphite">{examples}</Panel> : examples}
    </section>
  );
}

const button = (className: string, label: string, props: object = {}) => <button type="button" className={className} {...props}>{label}</button>;
const states = (className: string, label: string): Parameters<typeof Row>[0] => ({
  name: label,
  control: (state) => button(className, label, { "data-force": state }),
  more: [["Disabled", button(className, label, { disabled: true })], ["Busy", button(className, "Checking", { disabled: true, "aria-busy": true })]],
});

function States() {
  useEffect(() => {
    [...document.styleSheets].forEach(force);
  }, []);
  return (
    <main className="wrap" style={{ paddingBlock: 40 }}>
      <h1>Control states</h1>

      <Row {...states("button", "Primary button")} />
      <Row {...states("button button-secondary", "Secondary button")} />
      <Row dark {...states("button button-signal", "Signal button")} />
      <Row dark {...states("button button-secondary", "Secondary button on graphite")} />
      <Row name="Text link" control={(state) => <a className="text-link" href="#" data-force={state}>Set up your computer</a>} />
      <Row name="Segmented control" control={(state) => <div className="seg">{button("", "DevOps", { "data-force": state, "aria-pressed": false })}</div>}
        more={[["Selected", <Segmented label="Example" options={[["all", "All"], ["go", "Go"]]} value="all" onChange={none} />], ["Disabled", <div className="seg">{button("", "Python", { disabled: true })}</div>]]} />
      <Row name="Text field" control={(state) => <div className="field"><input aria-label="Example" data-force={state} defaultValue="0" /></div>}
        more={[["Disabled", <div className="field"><input aria-label="Disabled example" disabled defaultValue="0" /></div>]]} />
      <Row name="Text area" control={(state) => <div className="field"><textarea aria-label="Notes" rows={2} data-force={state} defaultValue="empty files" /></div>}
        more={[["Disabled", <div className="field"><textarea aria-label="Disabled notes" rows={2} disabled /></div>]]} />
      <Row name="List" control={(state) => <Field label="Lab">{(props) => <select {...props} data-force={state}><option>Backups that never ran</option></select>}</Field>}
        more={[["Disabled", <Field label="Lab">{(props) => <select {...props} disabled><option>Backups that never ran</option></select>}</Field>]]} />
      <Row name="Choice" control={(state) => <label className="choice" data-force={state}><input type="radio" name={`c-${state}`} data-force={state} /><span className="choice-text">The disk is full</span></label>}
        more={[["Selected and disabled", <Choices legend="Example" name="example" value="a" onChange={none} options={[{ value: "a", label: "Selected" }, { value: "b", label: "Disabled", disabled: true }]} />]]} />
      <Row name="Disclosure" control={(state) => <details><summary data-force={state}>Read the post-mortem</summary></details>} />
      <Row name="Step heading" control={(state) => <button type="button" className="step-toggle" aria-expanded="true" data-force={state}>What is the cause?</button>} />
      <Row dark name="Copy button" control={(state) => <div className="command"><code>refault ui</code><button type="button" data-force={state}>Copy</button></div>}
        more={[["As used", <CommandBlock lines={["refault ui"]} />]]} />
      <Row dark name="Row in a side list" control={(state) => <nav className="desk-list"><button type="button" data-force={state}><span>Files in /backups</span></button></nav>}
        more={[["Selected", <nav className="desk-list"><button type="button" aria-current="true"><span>Files in /backups</span></button></nav>]]} />
      <Row dark name="Run on the instrument" control={(state) => <div className="instrument-runs" style={{ gridTemplateColumns: "120px" }}><button type="button" aria-pressed="false" data-force={state}><i className="instrument-job" /><i className="instrument-file" /><span>01:00</span></button></div>}
        more={[["Selected", <div className="instrument-runs" style={{ gridTemplateColumns: "120px" }}><button type="button" aria-pressed="true"><i className="instrument-job" /><i className="instrument-file" /><span>01:04</span></button></div>]]} />
      <Row name="Lab row" control={(state) => <a className="row" href="#" data-force={state} style={{ width: 420 }}><span className="row-title">Backups that never ran</span></a>} />
      <Row name="Carry on" control={(state) => <a className="carry" href="#" data-force={state}><strong>The blip that would not end</strong></a>} />
      <Row dark name="Check, in refault ui" control={(state) => <div className="ui-work">{button("button button-signal", "Check", { "data-force": state })}</div>}
        more={[["Disabled", <div className="ui-work">{button("button button-signal", "Check", { disabled: true })}</div>], ["Busy", <div className="ui-work">{button("button button-signal", "Checking", { disabled: true, "aria-busy": true })}</div>]]} />
      <Row dark name="Tab, in refault ui" control={(state) => <div className="tabs">{button("", "Logs", { "data-force": state, "aria-selected": false, role: "tab" })}</div>}
        more={[["Selected", <div className="tabs">{button("", "Terminal", { "aria-selected": true, role: "tab" })}</div>]]} />
      <Row dark name="Terminal tab, in refault ui" control={(state) => <ul className="shell-list"><li>{button("", "app 1", { "data-force": state })}</li></ul>}
        more={[["Selected", <ul className="shell-list"><li>{button("", "app 2", { "aria-current": "true" })}</li></ul>]]} />
      <p style={{ marginTop: 40 }}><TextLink href="/">Back to the site</TextLink></p>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <States />
  </StrictMode>,
);
