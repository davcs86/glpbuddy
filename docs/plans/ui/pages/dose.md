# Dose

Routes: `/doses/new[?medication=&occurrence=]`, `/doses/[dose]`. A form reached from Home, Timeline and
Medications. Spec 7.2, 7.3.

## Content, in order

```text
Log dose | Edit dose                       (h1)
Medication   {name} · injection|pill       (always named; the chooser [ {name} ▾ ] is hidden when there
                                            is one; owner, 2026-12-23)
             Last dose today {time} · {amount}
                                           (Log dose only; Home's line, for the medication chosen; owner, 2026-12-24)
Amount (mg)  [ 0.5 ]                       (the unit in the label; owner, 2026-12-24. Prefilled from the plan,
                                            else the last dose)
When         [ date ] [ time ]             (prefilled now)
Site         {body map: eight labelled buttons; the suggested one is selected and says "Next"}
             {chosen site} · last used {date} · Next
             All sites as a list ›         (folded; open without JavaScript; owner, 2026-12-23)
             injections only
Counts as    Your dose due {weekday} {date}   [ Don't link ]        (the nearest within half an interval;
                                                                  may be one already marked missed)
Note         [__________]                  (optional)
[ Save ]  Cancel

— shown after Save, only when the dose is more than 12 hours from its due time —
This {medication} dose is {n} days later|earlier than planned. What about your next doses?
  (the medication's own name, a custom one too; owner, 2026-12-25)
  ( ) Keep my usual day ({weekday})        next dose {date}
  ( ) Count from this dose                 next dose {date}
[ Continue ]                               (no default; one must be chosen)
[ Decide later ]                           (keeps your usual day until you answer; Home asks again)

Delete this dose ›   [ Yes, delete this dose ]                      (edit only)
```

Wide page: medication, amount, when and site on the left; Counts as and the note on the right (audit, GB-54).

## Fixed words
- Body map buttons: the site's full name, then "last used {date}" or "not used yet"; the suggestion adds
  "Next". These are the accessible names.
- The site choice ends with "Not sure" (its accessible name), in the list and as a control beside the body map,
  in no colour of its own: it saves the dose with no site. The suggested site stays preselected; "Not sure" is
  never suggested (decided under the owner's delegation 2026-12-16).
- The app does not say why to rotate sites.

## States
New; new from a due occurrence (linked); new with nothing to link; edit; the late-or-early question; an
amount that is not one of the catalogue's strengths (accepted, no warning); pill (no Site). The question answered
too late: only "This question is no longer open." and [ Close ]. It was "This question has lapsed, so your usual day
stays." (owner, 2026-12-23), which is false where another device answered "Count from this dose" (review of 2026-12-25;
the new sentence waits for the owner). Home's "Answer" says the same when the question is gone and its dose is not.

Without JavaScript the amount does not follow another medication when one is chosen. The save is then refused once, at
the amount, with every other value kept: "Check the amount. It is now for {name}, in {unit}." The field holds the
chosen medication's own amount, or the one that was typed; the next Save stores it. (Review of 2026-12-24; the
sentence waits for the owner.)
