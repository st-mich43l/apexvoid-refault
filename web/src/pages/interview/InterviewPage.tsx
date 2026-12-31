import { useEffect, useState } from "react";
import { usePracticeData } from "../../practiceData";
import "../practice.css";
import { Report } from "./Report";
import { Room } from "./Room";
import { Setup } from "./Setup";

/** #report=3 shows the report of interview 3, so that a reload and Back work. */
function useReportNumber() {
  const read = () => Number(/^#report=(\d+)$/.exec(window.location.hash)?.[1] ?? 0);
  const [number, setNumber] = useState(read);
  useEffect(() => {
    const changed = () => setNumber(read());
    window.addEventListener("hashchange", changed);
    return () => window.removeEventListener("hashchange", changed);
  }, []);
  return number;
}

export default function InterviewPage() {
  const { interviews } = usePracticeData();
  const number = useReportNumber();
  const open = interviews.find((interview) => !interview.finished);
  const report = interviews.find((interview) => interview.id === number && interview.finished);

  useEffect(() => {
    document.title = "Interview practice | Refault";
  }, []);
  // A new view starts at its top.
  const view = open ? "room" : report ? `report-${report.id}` : "setup";
  useEffect(() => {
    window.scrollTo(0, 0); // Returns a promise in new browsers, which is not a cleanup.
  }, [view]);

  return open ? <Room interview={open} /> : report ? <Report key={report.id} interview={report} /> : <Setup />;
}
