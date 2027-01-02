# Design reference

The look of the website and `refault ui`. The home, case, setup and `refault ui` pictures are the built pages. The three interview screens are references: read their HTML for exact sizes, colours, spacing and wording. It needs an external script to run, so use the PNG files to see them. Do not copy the markup into the app or load anything from a font service.

| Screen | Markup | Picture |
|---|---|---|
| Home | `web/src/pages/Home.tsx` and `home.css` | `home.png` |
| Case | `web/src/pages/case/` and `web/src/case/` | `case.png`, `case-phone.png`, `case-review.png` |
| `refault ui`, a lab | `web/ui/src/` and `web/src/case/` | `ui-lab.png` |
| Architecture drill | `web/src/drill/` and `web/src/pages/drill/` | none yet |
| Interview setup | `interview-setup.html`, built in `Setup.tsx` | `setup.png`, `interview-setup-and-report.png` |
| Interview in progress | `interview-room.html` | `interview-room.png` |
| Interview report | `interview-report.html` | `interview-setup-and-report.png` |

## The idea

A precision instrument: a cool, quiet ground, graphite ink, fine rules and one signal colour. It should feel exact and calm, never decorated.

## Colours

| Name | Value | Use |
|---|---|---|
| Porcelain | `#EDF1F2` | Page ground |
| Paper | `#FAFCFC` | One raised surface at a time |
| Graphite | `#17242C` | Text, main buttons, instrument panels |
| Slate | `#3F525C` | Secondary text |
| Rule | `#C3CED2` | Dividing lines on a light ground |
| Signal | `#FFC72C` | See below |
| Petrol | `#0E5C73` | Link hover and keyboard focus on a light ground |
| Deep | `#111C23` | The darker part of a graphite panel: side lists and read-outs |
| Selected | `#263A45` | A selected row on graphite, with a 3 px light edge on its left |

**Signal yellow is rare.** Use it only for the one thing that needs attention: the faulty trace, the interviewer's question, the main action on a dark panel, or the skill to work on. Never use it as a page or section background, and never as text on a light ground. Focus rings on graphite use Signal.

## Type

- Archivo Variable for everything, and Commit Mono for commands, code and terminal output. Both are already self-hosted in the app. The mockups show Spline Sans Mono only because Commit Mono was not available there.
- Headings: weight 560, width 112 to 116%, letter spacing -0.02 to -0.035em. Lead with size and width, not heavy weight.
- Body: 17 px, line height 1.5 to 1.55. Nothing below 14 px except labels inside a chart.
- Use sentence case. No all-capital labels, no small labels above headings, no single word in another colour.

## Layout

- Content width 1200 px with 32 px side padding, 20 px up to 800 px. Header, content and footer share the same edges. The header is one line.
- Prefer ruled lists to grids of cards. One dark panel and at most one raised paper surface per view.
- Corners: 4 px on controls, 8 px on panels.
- A panel has a 1 px highlight inside its top edge, a tight shadow and a soft one. No gradients, glows or glass effects.
- Numbers use tabular figures.

## Controls

- Every control has hover, pressed and focus states, and selected, disabled and busy ones where they apply. See them all at `/states.html` while `npm run dev` is running. That page is not built into the website.
- Disabled is a quiet outline, never a grey block, and its label stays readable.
- A filled control that becomes usable changes at once. A fade would show white text on a half-faded ground.
- A selected item is never shown by colour alone: it has an edge, a weight or a raised surface.

## The case page

- One 64 px header: back to the labs, the title, four steps and "About this lab". It replaces the site's header.
- A step is told by its words and the shape of its bar: thick for the one shown, filled for done, hollow or pale for to come.
- The page fills the window. Evidence and questions scroll by themselves. Below 600 px of height, as at a high zoom, the page scrolls as usual.
- One step and one question at a time. An answered question is one line with its answer, and the explanation opens on request. Notes stay below every step.
- Logs wrap, with a button to turn that off. Times are a quiet column, and a container name repeated on every line is left out. Copying gives the recorded lines. No colour points at a line.
- Up to 800 px, a bar at the bottom turns between Evidence and Questions, and each side keeps its place.
- The review is a view of its own, at full width.

## `refault ui`

- It uses the case page's header, side list and question styles, from `web/src/case/`. Change them there, and both apps follow.
- The header has six steps, and Stop and Reset where the website has "About this lab".
- The side list holds the brief, the terminal, the logs, the check results and the files. A file with unsaved edits says so.
- "Check my fix" stays below the system, on the darker side, where signal yellow may be used.

## Architecture drill

- The task is read first, across the page. Below it the design is beside the changes, so that what a change does is seen.
- The diagram is two boxes wide at most, one row for each step from where requests arrive, and is read on a phone without scrolling sideways. A solid line is a call that is waited for, a dashed one is not, and each has the number it has in the list below.
- What differs from the design as given is told by a heavier line and a word, never by colour.

## Drills in `refault ui`

A code or testing drill uses the frame of a lab: the files and editor on the dark side, the check bar under them, and the task, results and hints beside them. A phone shows one side at a time. The result of a check is said in words first, then case by case. An architecture drill uses the screen of the website. A broken version is shown beside the correct one with the unchanged lines folded away.

## Interview

- Everything needed to start is in one screen at 1440 by 900. On a phone the button that starts is fixed at the bottom.
- An interview in progress replaces the site's header with one of its own.

## Behaviour

- Motion only answers an action, lasts under 200 ms, and respects reduced motion.
- Meet WCAG 2.2 AA. Controls are at least 44 px tall. Never show status by colour alone.
- One column at 390 px, with no sideways scrolling of the page.
