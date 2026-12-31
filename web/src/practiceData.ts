import { useSyncExternalStore } from "react";
import { createStore, KEY } from "./store";

export const store = createStore(() => window.localStorage);

window.addEventListener("storage", (event) => {
  if (event.key === null || event.key.startsWith(KEY)) store.refresh();
});

export const usePracticeData = () => useSyncExternalStore(store.subscribe, store.get);
