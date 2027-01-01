import type { ReactNode } from "react";

export type Choice = { value: string; label: string; note?: ReactNode; aside?: string; disabled?: boolean };

/** One of several, as ruled rows of radio buttons. */
export function Choices({ legend, name, options, value, onChange, disabled, className = "" }: {
  className?: string;
  legend: string;
  name: string;
  options: Choice[];
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
}) {
  return (
    <fieldset className={`choices ${className}`.trim()} disabled={disabled}>
      <legend>{legend}</legend>
      <div className="choices-rows">
        {options.map((option) => (
          <label key={option.value} className="choice">
            <input type="radio" name={name} value={option.value} checked={value === option.value} disabled={option.disabled} onChange={() => onChange(option.value)} />
            <span className="choice-text">
              <strong>{option.label}</strong>
              {option.note && <span className="choice-note">{option.note}</span>}
              {option.aside && <span className="choice-aside">{option.aside}</span>}
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
