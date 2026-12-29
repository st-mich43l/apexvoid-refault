import type { HTMLAttributes } from "react";

/** One graphite panel and at most one paper surface per view. */
export function Panel({ tone, className = "", ...rest }: { tone: "graphite" | "paper" } & HTMLAttributes<HTMLDivElement>) {
  return <div className={`panel panel-${tone} ${className}`.trim()} {...rest} />;
}
