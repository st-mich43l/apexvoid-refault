import { useEffect, useState } from "react";

type Loader<T> = () => Promise<{ default: T }>;

export const FAILED = "That could not be loaded. Reload the page and try again.";

/** A part of the case, fetched when a loader is first given, and whether that failed. */
export function useLoaded<T>(load: Loader<T> | undefined): [T | undefined, boolean] {
  const [loaded, setLoaded] = useState<{ from?: Loader<T>; value?: T; failed?: boolean }>({});
  useEffect(() => {
    if (!load) return;
    let wanted = true;
    load().then(
      (module) => wanted && setLoaded({ from: load, value: module.default }),
      () => wanted && setLoaded({ from: load, failed: true }),
    );
    return () => void (wanted = false);
  }, [load]);
  return load && loaded.from === load ? [loaded.value, loaded.failed === true] : [undefined, false];
}
