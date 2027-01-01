import { useEffect } from "react";
import { INSTALL } from "../install";
import { REPO } from "../App";
import { Button } from "../ui/Button";
import { CommandBlock } from "../ui/CommandBlock";
import { Panel } from "../ui/Panel";
import { TextLink } from "../ui/TextLink";

export function Install() {
  useEffect(() => {
    document.title = "Set up your computer | Refault";
  }, []);

  return (
    <article className="wrap lab-head install">
      <h1>Set up your computer</h1>
      <p className="lead">Fixing a lab happens on your own machine. Set it up once, and every lab starts from there.</p>

      <h2>What you need</h2>
      <ul>
        <li>Docker with Compose, running.</li>
        <li>Go 1.24 or newer.</li>
      </ul>
      <p>CI runs the labs on Linux. Docker Desktop on macOS and Windows is untested.</p>

      <Panel tone="graphite">
        <h3>Install the runner, then open it</h3>
        <CommandBlock lines={[INSTALL, "refault ui"]} />
        <p>Choose a lab there. It opens in your browser, served by the program on your own computer.</p>
        <h3>Or work with commands</h3>
        <CommandBlock lines={["refault start backups-that-never-ran", "refault check"]} />
        <p>Each lab page lists its commands in order.</p>
      </Panel>

      <p>If your shell cannot find <code>refault</code>, add the folder Go installs into, <code>$(go env GOPATH)/bin</code>, to your <code>PATH</code>.</p>
      <div className="install-next">
        <Button href="/#labs">Choose a lab</Button>
        <TextLink href={`${REPO}#-quick-start`}>Read the full instructions</TextLink>
      </div>
    </article>
  );
}
