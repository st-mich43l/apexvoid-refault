import { useState } from "react";
import { predict, type Progress } from "../../case/rules";
import { Button } from "../../ui/Button";
import { Choices } from "../../ui/Choices";
import { Field } from "../../ui/Field";
import type { Edit } from "./Questions";

export const SURE = [
  { value: "unsure", label: "Not sure", note: "It is a guess." },
  { value: "fairly", label: "Fairly sure", note: "The evidence points to it." },
  { value: "very", label: "Very sure", note: "I would act on it." },
];

export const sureName = (value: string) => SURE.find((one) => one.value === value)?.label ?? "Not said";

export function Predict({ progress, edit }: { progress: Progress; edit: Edit }) {
  const [changing, setChanging] = useState(false);
  const [text, setText] = useState<string>();
  const [confidence, setConfidence] = useState<string>();
  const [problem, setProblem] = useState("");
  const value = text ?? progress.prediction;
  const sure = confidence ?? progress.confidence;

  if (progress.prediction && !changing) {
    return (
      <div className="question">
        <p className="predicted">{progress.prediction}</p>
        <p className="muted">How sure you were: {sureName(progress.confidence).toLowerCase()}.</p>
        <p><Button tone="secondary" onClick={() => setChanging(true)}>Change my prediction</Button></p>
      </div>
    );
  }
  const save = () => {
    if (!value.trim() || !sure) return setProblem("Write what you think is wrong, and say how sure you are.");
    setProblem("");
    setChanging(false);
    edit((draft) => {
      predict(draft, value);
      draft.confidence = sure;
    });
  };
  return (
    <div className="question">
      <Field label="What do you think is wrong?" note="One or two sentences, before you see any options. Nothing marks this.">
        {(field) => <textarea {...field} rows={4} value={value} onChange={(event) => setText(event.target.value)} />}
      </Field>
      <Choices legend="How sure are you?" name="confidence" value={sure} onChange={setConfidence} options={SURE} />
      {problem && <p role="alert">{problem}</p>}
      <p><Button onClick={save}>Save my prediction</Button></p>
    </div>
  );
}
