# The medication catalogue, for review

This is the human-readable copy of `api/internal/catalog/catalog.json`, the catalogue embedded in the API binary
(design spec 7.1). The owner reads it before plan 6 merges.

**Catalogue version 1.**

Every half-life and time to peak below was read from the product's current US prescribing information on DailyMed
and is quoted in `docs/medications/label-research-2026-12-16.md` (researched 2026-12-16), the only source of these
numbers. No number here comes from anywhere else, and no entry ships without both values and a citation for each.

**The rule applied to each value**, as the coordinator decided: prefer a single printed value, or a printed median,
from any of the substance's labels; failing that, the midpoint of the printed range. A value and its citation may
come from different labels of the same substance (so tirzepatide's half-life is cited to Mounjaro and its time to
peak to Zepbound). "Converted" marks hours that are a unit conversion of a printed value in days or weeks
(1 day = 24 h, 1 week = 168 h); the hours themselves are not printed on the label.

The level model (spec 8.1) needs an absorption rate `ka` solved from the time to peak, which exists only while the
time to peak is below half-life / ln 2. It solves for all six entries; the API refuses to start otherwise.

---

## semaglutide, injection (`semaglutide-injection`)

Brands: Ozempic, Wegovy. Unit mg. Usual interval 7 days. Strengths offered: 0.25, 0.5, 1, 1.7, 2, 2.4 mg.

| Value | Hours | Quoted from the label | Document | Section | Revised | URL | Rule |
|---|---|---|---|---|---|---|---|
| Half-life | 168 | "With an elimination half-life of approximately 1 week, semaglutide will be present in the circulation for about 5 weeks after the last dose." | OZEMPIC (semaglutide) injection prescribing information | 12.3 | 5/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=adec4fd2-6858-4c99-91d4-531f5f2a2d79 | single printed value, converted from 1 week |
| Time to peak | 48 | "Maximum concentration of semaglutide is reached 1 to 3 days post dose." | OZEMPIC (semaglutide) injection prescribing information | 12.3 | 5/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=adec4fd2-6858-4c99-91d4-531f5f2a2d79 | midpoint of the printed range (24–72 h), converted from 1–3 days; neither semaglutide injection label prints a median |

## tirzepatide, injection (`tirzepatide-injection`)

Brands: Mounjaro, Zepbound. Unit mg. Usual interval 7 days. Strengths offered: 2.5, 5, 7.5, 10, 12.5, 15 mg.

| Value | Hours | Quoted from the label | Document | Section | Revised | URL | Rule |
|---|---|---|---|---|---|---|---|
| Half-life | 120 | "The apparent population mean clearance of tirzepatide is 0.061 L/h with an elimination half-life of approximately 5 days, enabling once-weekly dosing." | MOUNJARO (tirzepatide) injection prescribing information | 12.3 | 12/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=d2d7da5d-ad07-4228-955f-cf7e355c8cc0 | single printed value, converted from 5 days (Zepbound prints a range, 5–6 days, so Mounjaro's single value is preferred) |
| Time to peak | 24 | "Following subcutaneous administration, the median time (range) to maximum plasma concentration of tirzepatide is 24 hours (8 to 72 hours)." | ZEPBOUND (tirzepatide) injection prescribing information | 12.3 | 12/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=487cd7e7-434c-4925-99fa-aa80b1cc776b | printed median (Mounjaro prints the same range without a median) |

## liraglutide, injection (`liraglutide-injection`)

Brands: Victoza, Saxenda. Unit mg. Usual interval 1 day. Strengths offered: 0.6, 1.2, 1.8, 2.4, 3 mg.

| Value | Hours | Quoted from the label | Document | Section | Revised | URL | Rule |
|---|---|---|---|---|---|---|---|
| Half-life | 13 | "The mean apparent clearance following subcutaneous administration of a single dose of liraglutide is approximately 1.2 L/h with an elimination half-life of approximately 13 hours." | VICTOZA (liraglutide) injection prescribing information | 12.3 | 10/2025 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=5a9ef4ea-c76a-4d34-a604-27c5b505f5a4 | single printed value (both liraglutide labels print the same) |
| Time to peak | 11 | "Following subcutaneous administration, maximum concentrations of liraglutide are achieved at 11 hours post dosing." | SAXENDA (liraglutide) injection prescribing information | 12.3 | 6/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=3946d389-0926-4f77-a708-0acb8153b143 | single printed value (Victoza prints only the range 8–12 h) |

## dulaglutide, injection (`dulaglutide-injection`)

Brand: Trulicity. Unit mg. Usual interval 7 days. Strengths offered: 0.75, 1.5, 3, 4.5 mg.

| Value | Hours | Quoted from the label | Document | Section | Revised | URL | Rule |
|---|---|---|---|---|---|---|---|
| Half-life | 120 | "The elimination half-life of dulaglutide was approximately 5 days." | TRULICITY (dulaglutide) injection prescribing information | 12.3 | 11/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=463050bd-2b1c-40f5-b3c3-0a04bb433309 | single printed value, converted from 5 days |
| Time to peak | 48 | "Following subcutaneous administration, the time to maximum plasma concentration of dulaglutide at steady state ranges from 24 to 72 hours, with a median of 48 hours." | TRULICITY (dulaglutide) injection prescribing information | 12.3 | 11/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=463050bd-2b1c-40f5-b3c3-0a04bb433309 | printed median (at steady state) |

## semaglutide, oral (`semaglutide-oral`)

Brands: Rybelsus, Wegovy pill. Unit mg. Usual interval 1 day. Strengths offered: 1.5, 3, 4, 7, 9, 14, 25 mg.

| Value | Hours | Quoted from the label | Document | Section | Revised | URL | Rule |
|---|---|---|---|---|---|---|---|
| Half-life | 168 | "Semaglutide elimination half-life is approximately one week with an absolute clearance of approximately 0.04 L/hour in patients with type 2 diabetes." | RYBELSUS (semaglutide) tablets prescribing information | 12.3 | 1/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=27f15fac-7d98-4114-a2ec-92494a91da98 | single printed value, converted from one week |
| Time to peak | 1 | "Semaglutide maximum concentration was reached approximately 1-hour after oral administration of semaglutide tablets." | RYBELSUS (semaglutide) tablets prescribing information | 12.3 | 1/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=27f15fac-7d98-4114-a2ec-92494a91da98 | single printed value (the Wegovy tablets label prints the same, "1 hour") |

## orforglipron, oral (`orforglipron-oral`)

Brand: Foundayo. Unit mg. Usual interval 1 day. No strengths are offered: the research file prints none.

| Value | Hours | Quoted from the label | Document | Section | Revised | URL | Rule |
|---|---|---|---|---|---|---|---|
| Half-life | 39 | "The elimination half-life is approximately 29 to 49 hours after an oral dose." | FOUNDAYO (orforglipron) tablets prescribing information | 12.3 | 7/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=8ac446c5-feba-474f-a103-23facb9b5c62 | midpoint of the printed range (29–49 h); no single value is printed |
| Time to peak | 6 | "Maximum concentration of orforglipron is reached 4 to 8 hours post dose." | FOUNDAYO (orforglipron) tablets prescribing information | 12.3 | 7/2026 | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=8ac446c5-feba-474f-a103-23facb9b5c62 | midpoint of the printed range (4–8 h); no median is printed |
