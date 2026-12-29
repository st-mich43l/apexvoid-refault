import type { ReactNode } from "react";

/** A link that stands on its own line, tall enough to tap. */
export function TextLink({ href, children }: { href: string; children: ReactNode }) {
  return <a className="text-link" href={href}>{children}</a>;
}
