# Insights

Route: `/insights?from=&to=&medication=`. Spec 9.3, 10.2, 12.1.

## Content, in order

```text
Insights                                   (h1)
Range   3 months | 6 months | All | Custom [from] [to] [ Show these dates ]
Medication [ {name} ▾ ]                    (at once; without JavaScript a button Show; audit, GB-16)

By dose
  Amount    Dates              Doses  Weeks  Weight at start → end   Change    Per week
  0.25 mg   3 Sep – 24 Sep       4      4     {n} → {n}              {n}       {n}
  0.5 mg    1 Oct to today       6      6     …

By injection site
  Site                    Injections  Last used   Side effects within 7 days after
  Abdomen, upper left          5       {date}     Nausea 2 · Fatigue 1
  Left thigh                   3       {date}     none logged

Side effects by month     {month}: Nausea 4 · Headache 1
Intake, weekly averages   {week}: protein {n} g · calories {n} kcal · water {n}, against your targets
```

By dose and By injection site are tables where they fit; below that width each row is a block with the same facts, the
amount or the site as its heading (spec 9.3; owner, 2026-12-23). No bar stands in a row: its numbers are there
(owner, 2026-12-24).

Fixed sentence above the tables: "These are counts and differences from what you logged. They do not show
that one dose or site works better than another."

## States
Each block has its own empty state; no weight (By dose shows counts only); only pills (no site block).
