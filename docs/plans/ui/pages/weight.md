# Weight

Routes: `/weight`, `/weight/new`, `/weight/[entry]`. Spec 9.

## Content, in order

```text
Weight                                     (h1)          [ Add weight ]
Range   1 week | 1 month | 3 months | 6 months | Since the start
Colour by dose of   [ {medication} ▾ ]     (only with two or more; at once, without JavaScript a button Show)

{chart: daily points, the 7-day trend line, segments coloured by the dose in effect,
 a labelled marker where the dose changes, the goal as a labelled line
 | in maintenance: the band, no goal line}
Legend: ■ 0.25 mg  ■ 0.5 mg  ■ 1 mg

In this range   {change} · {average change} per week
Goal            {distance} to your goal of {goal}      | Inside the band {low} to {high}
                                                       | Above the band by {n} | Below the band by {n}
                {distance} below your goal of {goal}    (once the latest weight has passed it, seen from the
                                                        starting weight; "above" for a goal of gaining;
                                                        owner, 2026-12-24)
BMI             {value}                                 (only with a height in Profile)

Entries   {when} {value}  ›                 (newest first, each opens its edit form)
```

**Add / Edit** (form): Weight [___] {unit}, When [date][time], Note; edit adds Delete.

**Maintenance offer** (one dismissible card, the first time the trend reaches the goal): "Your trend has
reached your goal weight. You can switch the chart to a maintenance band." [ Set up maintenance ] [ Not now ]

## States
No entries; one entry (no trend, no change); no goal; no medication (one colour, no legend); maintenance on;
st and lb display; a range with no entries.


The chart is an SVG rendered on the server; "Entries" is its table. Its "Chart data" (spec 17) has the unit in the
headings ("Weight, kg"); st and lb stand in the cells (owner, 2026-12-23).

## Must not appear
Green for loss or red for gain; "great", "on track", "behind"; a projected goal date.
