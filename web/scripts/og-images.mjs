// Draws public/og/<id>.png, the picture shown when a link is shared. Run after
// adding a lab or changing a title or summary: npm run og. Needs Google Chrome.
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { chromium } from "playwright-core";
import { cards, stamp } from "./og-data.mjs";

const font = readFileSync(new URL("../node_modules/@fontsource-variable/archivo/files/archivo-latin-wdth-normal.woff2", import.meta.url)).toString("base64");
const out = new URL("../public/og/", import.meta.url);
const escape = (text) => text.replaceAll("&", "&amp;").replaceAll("<", "&lt;");

const page = ({ title, summary, facts }) => `<!doctype html><style>
@font-face { font-family: Archivo; font-weight: 100 900; font-stretch: 62% 125%; src: url(data:font/woff2;base64,${font}); }
body { margin: 0; width: 1200px; height: 630px; box-sizing: border-box; padding: 72px 80px; display: flex; flex-direction: column; background: #EDF1F2; color: #17242C; font-family: Archivo; }
b { font-size: 34px; font-weight: 650; font-stretch: 118%; }
h1 { margin: auto 0 28px; max-width: 980px; font-size: 76px; line-height: 1.04; font-weight: 560; font-stretch: 116%; letter-spacing: -0.035em; text-wrap: balance; }
p { margin: 0; max-width: 920px; font-size: 32px; line-height: 1.4; color: #3F525C; }
footer { margin-top: 44px; padding-top: 24px; border-top: 2px solid #17242C; font-size: 28px; }
</style><b>Refault</b><h1>${escape(title)}</h1><p>${escape(summary)}</p><footer>${escape(facts)}</footer>`;

mkdirSync(out, { recursive: true });
const browser = await chromium.launch({ channel: "chrome" });
const tab = await browser.newPage({ viewport: { width: 1200, height: 630 } });
const stamps = {};
const before = existsSync(new URL("stamps.json", out)) ? JSON.parse(readFileSync(new URL("stamps.json", out), "utf8")) : {};
let drawn = 0;
for (const card of cards()) {
  stamps[card.id] = stamp(card);
  // Leave a picture alone when its text has not changed.
  if (before[card.id] === stamps[card.id] && existsSync(new URL(`${card.id}.png`, out))) continue;
  drawn++;
  await tab.setContent(page(card));
  await tab.evaluate(() => document.fonts.ready);
  await tab.screenshot({ path: new URL(`${card.id}.png`, out).pathname });
}
await browser.close();
writeFileSync(new URL("stamps.json", out), `${JSON.stringify(stamps, null, 2)}\n`);
console.log(`drew ${drawn} of ${Object.keys(stamps).length} images in public/og`);
