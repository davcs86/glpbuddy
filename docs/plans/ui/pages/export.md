# Export

Routes: `/export`, `GET /export/pdf?from=&to=&sections=&notes=`, `GET /export/data?format=`. Spec 12.2, 12.4.

## Content, in order

```text
Export                                     (h1)

A PDF for your care team
  From [date]  To [date]                   A range of at most 366 days.
  Include  [x] Medications and schedules  [x] Dose history  [x] Weight  [x] Side effects
           [x] Intake  [x] Estimated level
           [ ] Include my notes
  [ Download PDF ]

All your data
  Everything you recorded, as files you can keep.
  ( ) JSON, one file    ( ) CSV, one file per table in a ZIP
  [ Download my data ]
  This is your own copy. glpbuddy cannot load it back in.
```

**The PDF** (print layout): header with your display name, the range and the date made; the sections in the
order above; the level chart carries its two sentences and the catalogue version; a footer on every page,
"Recorded by the person named above in glpbuddy. Not a medical record."

## States
Range too long; nothing ticked; an export already running ("Another export is being made. Try again in a
moment."); empty range (the PDF is still made and says "Nothing recorded" per section).
