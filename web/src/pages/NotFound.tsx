import { Button } from "../ui/Button";

export function NotFound() {
  return (
    <section className="wrap lab-head not-found">
      <h1>There is no page here</h1>
      <p className="lead">The lab may have been renamed.</p>
      <p><Button href="/#labs">See all labs</Button></p>
    </section>
  );
}
