# Design reference

Four screens that set the look of the website and `refault ui`. The HTML files are reference markup: read them for exact sizes, colours, spacing and wording. They need an external script to run, so use the PNG files to see them. Do not copy the markup into the app or load anything from a font service.

| Screen | Markup | Picture |
|---|---|---|
| Home | `home.html` | `home.png` |
| Interview setup | `interview-setup.html` | `interview-setup-and-report.png` |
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

**Signal yellow is rare.** Use it only for the one thing that needs attention: the faulty trace, the interviewer's question, the main action on a dark panel, or the skill to work on. Never use it as a page or section background, and never as text on a light ground. Focus rings on graphite use Signal.

## Type

- Archivo Variable for everything, and Commit Mono for commands, code and terminal output. Both are already self-hosted in the app. The mockups show Spline Sans Mono only because Commit Mono was not available there.
- Headings: weight 560, width 112 to 116%, letter spacing -0.02 to -0.035em. Lead with size and width, not heavy weight.
- Body: 17 px, line height 1.5 to 1.55. Nothing below 14 px except labels inside a chart.
- Use sentence case. No all-capital labels, no small labels above headings, no single word in another colour.

## Layout

- Content width 1200 px with 32 px side padding. Header, content and footer share the same edges.
- Prefer ruled lists to grids of cards. One dark panel and at most one raised paper surface per view.
- Corners: 3 px on controls, 6 px on panels.
- One soft shadow under a panel. No gradients, glows or glass effects.

## Behaviour

- Motion only answers an action, lasts under 200 ms, and respects reduced motion.
- Meet WCAG 2.2 AA. Controls are at least 44 px tall. Never show status by colour alone.
- One column at 390 px, with no sideways scrolling of the page.
