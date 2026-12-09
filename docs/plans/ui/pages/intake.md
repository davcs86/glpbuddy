# Intake

Routes: `/intake`, `/intake/new?kind=`, `/intake/[entry]`. Spec 6.2, 6.4.

## Content, in order

```text
Intake                                     (h1)
Today      Protein {n} of {target} g   [ + ]
           Calories {n} of {target} kcal   [ + ]
           Water {n} of {target} {ml|fl oz}   [ + ]   quick add: [ +250 ml ] [ +500 ml ]
Last 7 days   {a row per day: protein · calories · water, each against its target}
Entries today   {time} Protein 30 g  ›
[ Set daily targets ]                       (links to Profile)
```

**Add / Edit** (form): Kind (fixed by the button), Amount [___] {unit}, When [date][time], Note.

Fixed sentence: "Type the numbers from wherever you track food. glpbuddy has no food list."

## States
No targets (totals only); no entries; water in US fl oz (quick adds become 8 and 16 fl oz).
