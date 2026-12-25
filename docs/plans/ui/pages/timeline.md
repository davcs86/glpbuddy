# Timeline

Route: `/timeline?from=&to=&types=`. Spec 6.4.

## Content, in order

```text
Timeline                                   (h1)
Range   Last 7 days | Last 30 days | Custom [from] [to]  [ Show these dates ]
Show    [x] Doses  [x] Weight  [x] Side effects  [x] Intake      (chips)

{day, in your time zone: Today | Yesterday | {date}}         (owner, 2026-12-24)
  08:10  Dose · {medication} {amount} · {site}  ›
  08:30  Weight · {value}  ›
  14:00  Side effect · Nausea · mild  ›
  Day total: protein {n} g · calories {n} kcal · water {n}
{previous day} …
[ Older ]
```

Each row is a link to its edit form. An entry a client added through MCP says "added through MCP" (spec 21). Skipped doses appear as "Skipped · {medication} {amount}".
A tick shows its result at once; without JavaScript a button Show does it (audit, GB-16). With none ticked every kind is
shown and ticked.
Wide layout: controls left, entries right.

## States
Empty range ("Nothing in this range"); filters exclude everything; first use ("Nothing logged yet" with
[ Log dose ], or without a medication [ Add medication ], and neither Range nor Show;
owner, 2026-12-23).
