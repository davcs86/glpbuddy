# Side effects

Routes: `/side-effects`, `/side-effects/new`, `/side-effects/[entry]`, `/side-effects/names`. Spec 10.

## Content, in order

```text
Side effects                               (h1)          [ Log side effect ]
Range   Last 30 days | Last 3 months | All

By effect     Nausea 6 · Fatigue 3 · Headache 1               (counts, most logged first)
Entries       {when} Nausea · mild · 2 days after a dose of {medication}   ›
              ("the same day as a dose of {medication}" on the date of the dose; owner, 2026-12-24)
              (the days are those of the calendar in the person's zone, on the pages and in the PDF; spec 10.2)
[ See them on the estimated level ]
```

**Log** (form):

```text
What did you feel?   [ ] Nausea [ ] Vomiting [ ] Diarrhoea [ ] Constipation [ ] Heartburn or reflux
                     [ ] Stomach pain [ ] Bloating [ ] Burping [ ] Reduced appetite [ ] Fatigue
                     [ ] Headache [ ] Dizziness [ ] Injection-site reaction [ ] Hair thinning
                     [ ] {your own names}            [ Edit your own names ]
How strong?          ( ) Mild ( ) Moderate ( ) Severe ( ) Not sure   (optional; one for all ticked)
When                 [date] [time]
Note                 [__________]
[ Save ]
```

"Not sure" is preselected and saves no severity; on edit it clears one. The toast: "Side effect logged", for several
"Side effects logged" (owner, 2026-12-23).

**Your own names** (form): add, rename, remove. Removing a name with entries is refused: "You have entries
with this name." With none: "No names of your own yet." (owner, 2026-12-23).
Removing one toasts "Name removed" with Undo, which adds it again (audit, GB-36).
Renaming one that was removed on another device: "This name was removed on another device, so it can't be saved." and
the list is read again (review of 2026-12-25; the sentence waits for the owner).

Fixed sentence under the list: "glpbuddy records what you felt and when. It cannot tell what caused it. If
something worries you, contact your care team."

## States
Empty; several effects saved at once (one entry each); thirty own names (Add disabled, with the reason).
