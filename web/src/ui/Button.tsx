import type { ReactNode } from "react";

type Tone = "primary" | "secondary" | "signal";

/** A link when it has an href, a button otherwise. Signal is only for a graphite ground. */
export function Button({ href, tone = "primary", onClick, disabled, children }: { href?: string; tone?: Tone; onClick?: () => void; disabled?: boolean; children: ReactNode }) {
  const className = tone === "primary" ? "button" : `button button-${tone}`;
  return href
    ? <a className={className} href={href}>{children}</a>
    : <button type="button" className={className} onClick={onClick} disabled={disabled}>{children}</button>;
}
