/** The lab's text marks a command with backticks, as Markdown does. */
export const ticks = (text: string) => text.split("`").map((part, i) => (i % 2 ? <code key={i}>{part}</code> : part));
