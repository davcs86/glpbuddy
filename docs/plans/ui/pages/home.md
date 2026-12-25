# Home

Route: `/`. Spec 7.4. Rows arrive plan by plan; a row whose plan has not shipped is absent, never a stub.

## Purpose
Answer "when is my next dose, and where" at a glance, and log from here.

## Content, in order

The title is "Home" for everyone; who is signed in stands on Account (audit, GB-83).

```text
A question about a dose                    (only while one is pending; spec 7.3)
  Your {medication} dose on {date} was {n} days later than planned. Keep your usual day, or count from that dose?
  [ Answer ]
  (one per dose, with its medication's own name, a custom one too; owner, 2026-12-25)

Next dose
  {medication} · {planned amount}
  Last dose today {time} · {amount}                   | Last dose yesterday {time} · {amount}, then with its date;
                                                       nothing about whether another one is due (owner, 2026-12-24)
  Due {weekday} {time} · in 2 days 4 hours           |  Due since {weekday} {time}
  (a due day seven days away or more, ahead or behind, has its date: "Due Saturday 2 January 08:00 · in 9 days
   21 hours", "Due since Tuesday 15 December 08:00"; owner, 2026-12-24)
  [ Log dose ]                                        (the page's one primary action)
  [ Skip this dose ]                                  (secondary, behind a confirm)
  (one block per medication with a schedule, soonest first)

Suggested site
  {site name} · last used {date}        [ See all sites ]

Estimated level now
  {medication}: about {amount} {unit}
  (with several medications the numbers of the level page, spec 8.3)
  {small chart: last interval and next, planned part dashed; without a running schedule it ends at now}
  Estimated from the doses you logged and published averages for this medication.
  It is not a measurement of your body and not medical advice.

Weight
  {latest} · {date}
  {change} since you started · {change} in the last 30 days
  | in maintenance: {latest} · inside the band {low} to {high}
  [ Add weight ]

Today
  Protein {n} of {target} g  [ + ]     Calories {n} of {target} kcal  [ + ]     Water {n} of {target}  [ + ]

Latest entries
  {when} {what}  ›         (five rows)       [ Timeline ]
```

Wide layout: left = Next dose, Suggested site, Latest entries; right = Estimated level, Weight, Today. The source
order stays the one above (spec 7.4): on this page the kit's "source order = reading order" (DESIGN 2.1) does not
hold (owner, 2026-12-23).

## States
- **An account that only manages people**: one card, "This account manages people. It has no record of its
  own." [ Manage people ] (spec 5.1). Nothing else.
- **An account without a role**: one card, "This account has no role yet. Ask an administrator to give you one."
  No button (owner, 2026-12-24).
- **No profile yet**: Home shows the welcome form (`welcome.md`).
- **No medication yet**: "Add your medication to start." [ Add your medication ]
- Medication but no schedule: the Next dose block says "No schedule" with [ Set a schedule ] and [ Log dose ].
- No dose yet: no level block. No weight yet: the Weight block is "No weight yet" and [ Add weight ].
- No targets: Today shows totals without "of".
- Custom medication without values: no level line for it.
- Schedule paused: "Paused" in place of the countdown.


## Must not appear
A streak, a score, a celebration, a colour that grades the weight change, the word "overdue" in red alone.
