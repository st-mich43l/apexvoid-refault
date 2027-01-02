// The rules of the model, in plain English, each with documentation that
// supports it. The same file is what `refault drill rules` prints.
import rules from "../../../internal/drill/model/rules.json";
import { TextLink } from "../ui/TextLink";

const source = (link: string) => new URL(link).hostname.replace(/^www\./, "");

export function ModelRules() {
  return (
    <section className="model-rules" aria-labelledby="model-name">
      <h2 id="model-name">A simplified model</h2>
      <p>A check works out each scenario on a model of the design, not on a real system. A real one has far more to it: the model ignores, for one, how long it takes to fail over or to add copies. These are all its rules.</p>
      <ol>
        {rules.map((rule) => (
          <li key={rule.rule} value={rule.rule}>
            {rule.text}
            <span className="model-sources">
              {rule.links.map((link) => <TextLink key={link} href={link}>Source: {source(link)}<span className="visually-hidden"> for rule {rule.rule}</span></TextLink>)}
            </span>
          </li>
        ))}
      </ol>
    </section>
  );
}
