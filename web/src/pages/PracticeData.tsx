import { useState } from "react";
import { download } from "../download";
import { store, usePracticeData } from "../practiceData";
import { Button } from "../ui/Button";

/** Where the answers are kept, and the way to remove them. */
export function PracticeData() {
  usePracticeData(); // Read again after a change.
  const [asking, setAsking] = useState(false);
  const [deleted, setDeleted] = useState(false);
  const aside = store.aside();

  return (
    <div className="practice-data">
      {store.blocked()
        ? <p className="notice" role="status">Your browser does not let this page store anything, so your answers are kept only while this page stays open.</p>
        : <p>Your answers and progress are kept in this browser's own storage. Nothing is sent to a server.</p>}
      {aside.length > 0 && (
        <div className="notice">
          <p>Earlier saved data could not be read. It has been kept aside, unchanged.</p>
          <Button tone="secondary" onClick={() => download("refault-old-data.txt", aside.join("\n"), "text/plain")}>Download the old data</Button>
        </div>
      )}
      {asking ? (
        <div className="confirm">
          <p>This removes your answers, notes and progress from this browser. It cannot be undone.</p>
          <Button onClick={() => { store.clear(); setAsking(false); setDeleted(true); }}>Delete it</Button>
          <Button tone="secondary" onClick={() => setAsking(false)}>Keep it</Button>
        </div>
      ) : (
        <Button tone="secondary" onClick={() => { setAsking(true); setDeleted(false); }}>Delete my practice data</Button>
      )}
      <p role="status">{deleted ? "Your practice data is deleted." : ""}</p>
    </div>
  );
}
