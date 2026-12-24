# Medications

Routes: `/medications`, `/medications/new`, `/medications/[medication]`. Spec 7.1.

## Content, in order

```text
Medications                                (h1)          [ Add medication ]

  {name} · injection · {current amount} every 7 days
    Next dose {date}                     [ Schedule ]  [ Edit | Archive | Delete ]
    | Due since {weekday} {time}         (a late dose, in Home's words; owner, 2026-12-24)
  {name} · pill · no schedule            [ Set a schedule ]  [ Edit | Archive | Delete ]

Archived
  {name} · {first dose} to {last dose} · {n} doses              [ Restore ]
```

Restoring does not resume the schedule, so its toast says "Medication restored. Its schedule is paused.", with a link
Schedule that opens its sheet; without a schedule only "Medication restored" (owner, 2026-12-24).

**Add medication** (form):

```text
Which medication?   [ search: brand or generic name ]
   Ozempic (semaglutide, injection) … / Semaglutide, no brand (injection) … / Something else
                                       (the substance after its brands; owner, 2026-12-23)
— if from the list —
Strength you take now   ( ) 0.25 mg ( ) 0.5 mg ( ) 1 mg …  ( ) Another amount [____]
— if Something else —
Name [______]   Taken as (•) Injection ( ) Pill   Unit (•) mg ( ) mcg ( ) units ( ) ml
Half-life [___] hours   Time to peak [___] hours        (both optional)
  Leave these empty and everything works except the estimated level.
[ Save ]
```

Wide page: the medication on the left; the two optional values of "Something else" on the right (audit, GB-54).

**Edit** (form), for a medication of one's own: its name and its two values; Archive behind a disclosure
("Its schedule ends. Its doses stay on your timeline."). One with no doses can be deleted instead.

**Archive**, or **Delete** for one with no doses, in place of Edit for a medication from the catalogue, which has nothing
to edit (owner, 2026-12-24):

```text
Archive medication | Delete medication
{name} · {injection | pill} · {unit}
Change the amount in its schedule.          [ Schedule ]
Its schedule ends. Its doses stay on your timeline.  |  It has no doses. Deleting it can't be undone.
[ Archive ] | [ Yes, delete this medication ]   Cancel
```

## States
Empty ("No medications yet."; with an archive "No active medications.", owner, 2026-12-23); eight active
medications (Add is replaced by "Archive one to add another"); catalogue search with no match (offers
"Something else"); only one of the two custom values typed (asks for both or neither).
