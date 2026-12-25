# Schedule

Routes: `/medications/[medication]/schedule`, `POST …/occurrences/[occurrence]/skip`. A form reached from
Medications and Home. Spec 7.3, 11.

## Content, in order

```text
Schedule for {medication}                  (h1)
Every (days)  [ 7 ]                        (units in the labels; owner, 2026-12-24)
Starting   [ date ]        At  [ time ]    ({your time zone})

Dose plan  — what your prescriber told you —
  Step 1 (mg)  [ 0.25 ]   Step 1, doses  [ 4 ]
  Step 2 (mg)  [ 0.5  ]   Step 2, doses  [ 4 ]
  Step 3 (mg)  [ 1    ]   from then on
  [ Add a step ]
Where you are  Step [ 1 ▾ ], [ 0 ] of its doses already taken     (default: the start of the plan)

Remind me  [x] When a dose is due
           [ ] Again after [ 24 ] hours if I haven't logged it

Coming up  {date} {amount} · {date} {amount} · {date} {amount}     (read-only preview)
[ Save ]  Cancel

Pause this schedule ›
```

Wide page: every, starting, at and the dose plan on the left; where you are, the reminders and Coming up on the right
(audit, GB-54).

## Fixed words
- Under Where you are: "Set this if you started before using glpbuddy or changed the plan."
- There is no "remove": a schedule with history can only be paused (spec 7.3).
- Under Dose plan: "glpbuddy follows the plan you enter. It does not suggest doses."
- A step counts doses you logged; a skipped dose does not use one up. Said once, under the plan.
- A row left empty is no step. "Step" names the row as it is drawn; a chosen row that is empty is refused at its
  amount: "Enter an amount, like 0.25", in mcg "Enter a whole amount, like 250".
- Skip (from Home): "Skip the dose due {date}? It stays in your timeline as skipped and your plan does not
  move on." Then "You cannot take this back.", while no method takes a skip back (owner, 2026-12-24).
  Refused, only: "This dose is no longer due, so it can't be skipped." and [ Close ] (owner, 2026-12-23).
  Opened from a page read before the dose was logged or skipped: that page stays and says "This dose is no longer
  due." (review of 2026-12-25; the sentence waits for the owner).
- A medication archived on another device was not deleted: opening or saving its schedule says "This medication was
  archived on another device." (review of 2026-12-25; the sentence waits for the owner).

## States
New; edit (the preview shows where in the plan you are: "Step 2, dose 3 of 4"); paused; one open-ended step;
an interval of 1 day (pill); saving changes future doses only, and the form says so.
