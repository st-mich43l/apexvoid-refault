/** Text from a lab file, in which `code` is between backticks. */
export const Text = ({ children }: { children: string }) => <>{children.split("`").map((part, i) => (i % 2 ? <code key={i}>{part}</code> : part))}</>;
