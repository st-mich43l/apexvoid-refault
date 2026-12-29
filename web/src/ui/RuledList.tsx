import type { ReactNode } from "react";

/** Rows divided by fine rules, used instead of a grid of cards. */
export function RuledList<T>({ items, itemKey, children, className = "" }: { items: T[]; itemKey: (item: T) => string; children: (item: T) => ReactNode; className?: string }) {
  return (
    <ul className={`ruled ${className}`.trim()}>
      {items.map((item) => <li key={itemKey(item)}>{children(item)}</li>)}
    </ul>
  );
}
