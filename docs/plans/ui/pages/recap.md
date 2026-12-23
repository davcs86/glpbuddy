# Recap

Routes: `/recap`, `GET /recap/pdf`. Spec 12.3.

## Content, in order

```text
Your recap                                 (h1)
Since {start date} · {n} weeks

Weight        Started at {n} · now {n} · lowest {n} · change {n}
Medications   {name}: first dose {date} · {n} doses · now {amount}
Dose steps    0.25 mg → 0.5 mg → 1 mg
Sites         {n} of your {m} sites used
Side effects  Most logged: Nausea {n} · Fatigue {n} · …        (five at most)
Maintenance   {n} weeks · inside the band on {n}% of days      (only in maintenance)

[ Download as a one-page PDF ]
```

Facts in a fixed order. No praise, no comparison with anyone, no "journey". There is no link that shows
this page to someone who is not signed in as you.

## States
Too little to recap ("Log a dose and a weight to see your recap." with [ Log dose ], or
without a medication [ Add medication ], and [ Add weight ]; owner, 2026-12-23); no weight; maintenance on.
