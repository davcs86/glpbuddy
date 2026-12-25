# Estimated level

Route: `/level?range=&effects=`. Spec 8, 10.3.

## Content, in order

```text
Estimated level                            (h1)
Estimated from the doses you logged and published averages for this medication.
It is not a measurement of your body and not medical advice.

Range   2 weeks | 1 month | 3 months | 6 months | All
[ ] Show side effects                      (at once; without JavaScript a button Show; audit, GB-16)

{medication}: add a half-life and a time to peak to see an estimate      [ Edit {medication} ]
                                           (a custom one without them; owner, 2026-12-24)

{chart: one line per medication, told apart by its tone, a filled shape at its logged doses and, with several,
 a number at its end and before its name in the legend (spec 8.3; owner, 2026-12-24); a tick for each dose on the time axis;
 the part from now to one dosing interval ahead dashed and labelled "Planned"; the line of a medication
 without a running schedule ends at now (spec 8.2; owner, 2026-12-23);
 a dose that is due but not logged adds nothing;
 one medication: axis in its unit
 several: axis "% of each medication's peak in this range"}

Now       {number} {medication}: about {amount} {unit}              (the number with several medications only)
Peaks and troughs in this range
  {medication}   Peak {amount} on {date}   Lowest {amount} on {date}
Planned   {date}: about {amount} if you take {planned amount} on time
          | {number} {medication} · {date}: about …   (with several medications, in the order of the dates;
                                                       owner, 2026-12-24)

How this is worked out ›
  Each dose is assumed to be absorbed and then cleared at steady rates, using two published
  averages for {medication}: a half-life of {n} hours and a time to peak of {n} hours.
  Source: {document}, {section}, revised {date}. Catalogue version {v}.
  It does not know your weight, your kidneys, where you injected or what you ate.
```

With "Show side effects": a marker per side effect on its medication's line, then

```text
Side effects in this range
  {date} {effect} · {severity} · {n} days after a dose of {medication}
  ("the same day as a dose of {medication}" on the date of the dose; owner, 2026-12-24)
When in the dosing interval
  Nausea        early {n} · middle {n} · late {n}
```

## Fixed words
The two sentences at the top and the whole "How this is worked out" block are fixed (spec 8.4; owner to
confirm, spec 19). For a custom medication the first becomes "Estimated from the doses you logged and the
half-life and time to peak you entered." and the source line becomes "Your own values."

## States
No doses; only custom medications without values (the line above, for each); one medication; several; a paused
schedule (no planned part); side effects on with none in range.

The chart is an SVG rendered on the server; the three text blocks are its numbers as text.


## Must not appear
A unit of concentration; a target band; "low", "high", "therapeutic", "enough"; any colour that grades.
