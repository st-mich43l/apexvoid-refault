import { useDeferredValue, useEffect, useRef, useState } from "react";
import { Find, Lines, WrapButton } from "../../src/case/parts";
import { Button } from "../../src/ui/Button";
import { get, why } from "./api";

export function Logs({ services, shown, tick }: { services: string[]; shown: boolean; tick: number }) {
  const [service, setService] = useState("");
  const [logs, setLogs] = useState<{ text: string; lines: number }>();
  const [failed, setFailed] = useState("");
  const [find, setFind] = useState("");
  const [wrap, setWrap] = useState(true);
  const [again, setAgain] = useState(0);
  const wanted = useDeferredValue(find.trim());
  const pane = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!shown) return;
    let current = true;
    get<{ logs: string; lines: number }>(`/api/logs?service=${encodeURIComponent(service)}`).then(
      (found) => current && (setLogs({ text: found.logs, lines: found.lines }), setFailed("")),
      (caught) => current && setFailed(why(caught)),
    );
    return () => void (current = false);
  }, [shown, service, tick, again]);
  // A log is read from its end.
  useEffect(() => {
    if (pane.current) pane.current.scrollTop = pane.current.scrollHeight;
  }, [logs]);

  return (
    <>
      <div className="desk-head repeats-list">
        <div>
          <h2>Logs</h2>
          <p>{logs ? `The last ${logs.lines} lines of each service.` : "What the services print."}</p>
        </div>
        <div className="desk-tools">
          <label className="pick-one">Service
            <select id="log-service" value={service} onChange={(event) => setService(event.target.value)}>
              <option value="">All services</option>
              {services.map((one) => <option key={one} value={one}>{one}</option>)}
            </select>
          </label>
          <Find text={logs?.text ?? ""} find={find} wanted={wanted} onChange={setFind} />
          <WrapButton wrap={wrap} onChange={setWrap} />
          <Button onClick={() => setAgain((before) => before + 1)}>Refresh</Button>
        </div>
      </div>
      {failed && <p className="tool-row" role="alert">{failed}</p>}
      <div className="desk-pane" ref={pane} tabIndex={0} role="region" aria-label="Logs">
        {logs ? <Lines text={logs.text} wanted={wanted} numbered={false} log wrap={wrap} /> : !failed && <p className="desk-empty">Loading the logs.</p>}
      </div>
    </>
  );
}
