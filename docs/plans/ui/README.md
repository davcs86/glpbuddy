# glpbuddy: page specs (pre-prototype)

Date: 2026-12-09. Status: **draft for the owner**, written with the design spec
(`docs/superpowers/specs/2026-12-09-glpbuddy-design.md`, "the spec" below).

## What these are, and what they are not

Each file under `pages/` says what one screen is for, what it shows and in which order, its fixed words and
its states. That is enough to build a prototype from and to plan the methods a page needs.

They are **not** measured specs. No number in these files is a layout measurement, and the sketches show
order and content, not appearance. The look (the palette, the icon, the body map) is the owner's decision before
plan 3 (spec 17 and 19).

## The system these pages are built on

The kit's design system, vendored at `.agents/design-system/` once the tenant is generated, and implemented by
`@hom3lab/tenant-kit-ui`; `@hom3lab/tenant-kit-server` for everything server-side (the `add-screen` skill). It is
HBT's design system made product-neutral, so these pages follow it already: forms in sheets over their own pages,
`Tabs` for ranges, `RadioGroup` rows for one choice (units side by side, spec 17), chips for filters (labels around
checkboxes, which work without JavaScript),
a phone tab bar of three primary entries then More, and charts as the tenant's own SVG with a "Chart data"
collapsible table. That fixes, for every page here:

- a route under `ui/src/routes/(app)/`, outside the kit's `account/` and `admin/`;
- data loaded on the server through the generated client with the person's session; the browser never calls
  the API;
- the kit's components (`PageHeader`, `Card`, `Table`, `Field`, `Input`, `Button`, `Alert`, `Dialog`,
  `Badge`, `FormErrorSummary`), exactly one `h1` per page, tokens instead of raw colours;
- forms as form actions, posted the way the kit's account page does, keeping their input until success;
- an end-to-end test with an axe check per screen.

The sketches use plain words for controls ("Range: 1 week | 1 month", a body map of labelled buttons, a
chart). Where the kit's package has no such part, that is an open item (spec 17), not a licence to improvise.

Rules these pages add to the kit's, from `AGENTS.md` ("Rules (glpbuddy)"): one primary action per screen;
colour is never the only signal; nothing celebrates, scores or grades; every chart has its numbers as text;
fixed words are copied, not reworded.

## Words used everywhere

| Thing | Word |
|---|---|
| A dose of an injection or a pill | "dose" (never "shot" or "jab" in fixed copy) |
| The model's output | "estimated level" |
| A scheduled dose not yet taken | "due", then "due since" |
| A side effect's link to a dose | "after", "within 7 days of" (never "caused by"); the days after it are days of the calendar (spec 10.2) |
| The person | "you" |
| When an entry was, `{when}` | "09:37" today, "Yesterday 09:37", "22 Dec, 09:37" this year, "22 Dec 2025" before that; no dot after it (owner, 2026-12-24). A day of an earlier year that lies at most 30 days back keeps its clock: "31 Dec 2026, 09:37" (owner, 2026-12-25) |
| A day, `{date}` | "22 Dec", "22 Dec 2025" of another year; as the heading of a list "Today", "Yesterday", "Tomorrow" (owner, 2026-12-24) |
| The zone of a page’s times | they are in the person’s; where the browser is in another, one line under them, and under the date and time of a form, says "Times are in {zone}"; without JavaScript it always does. Where a page shows days alone there is none; the schedule form names the zone beside its time (kit DESIGN 9, rule 9) |
| A day on which a dose is due | with its weekday: "Tuesday" up to six days away, else "Saturday 2 January" (owner, 2026-12-24); on Medications "Next dose {date}" |
| The longest range | "All", also where it begins at the start (owner, 2026-12-24) |
| The range control | its segments are as wide as their words, at least 44 px, and no word breaks: on this the kit's COMPONENTS 7, equal widths, does not hold (owner, 2026-12-24) |
| A row of a list that opens its edit form | ends with "›" (owner, 2026-12-23) |
| A save refused after its form was closed | a toast, "Couldn't save. {reason}" (owner, 2026-12-23) |
| An entry deleted on another device | on opening "This entry was deleted on another device.", on saving "This entry was deleted on another device, so it can't be saved."; the page stays and its list is read again (owner, 2026-12-24). Its address, visited, is the kit's 404. A question, a scheduled dose, an archived medication and an own name are no deleted entry and have their own sentence, on their page's spec (owner, 2026-12-25) |
| A form of a page itself whose save fails | the page and every value stay; the kit's sentence stands beside the button (audit, GB-02) |
| A download that fails | in its card: the kit's "No connection…" or "Something went wrong on our side…" (audit, GB-02) |
| A form that adds an entry, sent twice | one entry; with other values "This was already saved, with the values from before your change…" (audit, GB-01) |
| An apostrophe in a sentence on a page | curved (’), also where these files type it straight (owner, 2026-12-23) |

## Pages

See `route-map.md`.
