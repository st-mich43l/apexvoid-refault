import type { ReactNode } from "react";
import { CaseHeader } from "../../case/header";
import type { Lab } from "../../labs";

/** The header of a case: back to the labs, the title, the steps and the lab. */
export function LabHeader({ lab, children }: { lab: Lab; children?: ReactNode }) {
  return (
    <CaseHeader back={{ href: "/#labs", label: "Labs" }} title={lab.title} end={<a className="case-about" href={`/labs/${lab.id}`}>About this lab</a>}>
      {children}
    </CaseHeader>
  );
}
