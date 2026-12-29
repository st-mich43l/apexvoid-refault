import { useId, type ReactNode } from "react";

/** A label, one control and an optional note. The control receives the ids. */
export function Field({ label, note, children }: { label: string; note?: string; children: (props: { id: string; "aria-describedby"?: string }) => ReactNode }) {
  const id = useId();
  const noteId = note ? `${id}-note` : undefined;
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      {children({ id, "aria-describedby": noteId })}
      {note && <p className="field-note" id={noteId}>{note}</p>}
    </div>
  );
}
