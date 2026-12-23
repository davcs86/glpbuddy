# Timeline

Route: `/timeline?from=&to=&types=`. Spec 6.4.

## Content, in order

```text
Timeline                                   (h1)
Range   Last 7 days | Last 30 days | Custom [from] [to]
Show    [x] Doses  [x] Weight  [x] Side effects  [x] Intake

{day, in your time zone}
  08:10  Dose · {medication} {amount} · {site}  ›
  08:30  Weight · {value}  ›
  14:00  Side effect · Nausea · mild  ›
  Day total: protein {n} g · calories {n} kcal · water {n}
{previous day} …
[ Older ]
```

Each row is a link to its edit form. An entry a client added through MCP says "added through MCP" (spec 21). Skipped doses appear as "Skipped · {medication} {amount}".
Wide layout: controls left, entries right.

## States
Empty range ("Nothing in this range"); filters exclude everything; first use ("Nothing logged yet" with
[ Log dose ], or without a medication [ Add medication ]; owner, 2026-12-23; the page then shows neither Range nor
Show; open, 2026-12-23).
