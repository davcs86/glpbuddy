# GLP-1 / GIP catalog: half-life and tmax from official US labels

Researched 2026-12-16. All values come from the current US prescribing information (PI) as served by
DailyMed (dailymed.nlm.nih.gov, U.S. National Library of Medicine). Every label was available in the US,
so no EU SmPC was needed. Every quoted sentence below was read in this session in the SPL XML
(`/dailymed/services/v2/spls/<setid>.xml`) and checked again, word for word, in the rendered DailyMed page
(`/dailymed/drugInfo.cfm?setid=<setid>`). "Revised" is the PI Highlights revision date printed on the
DailyMed page, just before "FULL PRESCRIBING INFORMATION: CONTENTS". Medication Guide and IFU dates in the
same document are different, and are not used here.

Hour values marked "(conv.)" are unit conversions of the printed day or week values (1 day = 24 h,
1 week = 168 h). They are not printed in the label. "Midpoint" means a midpoint I computed because the
label prints only a range and no median.

## Summary table

| entry id | half_life_hours | tmax_hours | source | revision date (printed) | URL |
|---|---|---|---|---|---|
| 1a semaglutide SC (Ozempic) | ~1 week = 168 (conv.) | 1 to 3 days = 24–72 (conv.); midpoint 48, no median printed | OZEMPIC (semaglutide) injection PI, Novo Nordisk, §12.3 | Revised: 5/2026 (SPL effective 2026-06-01, v20) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=adec4fd2-6858-4c99-91d4-531f5f2a2d79 |
| 1b semaglutide SC (Wegovy injection) | ~1 week = 168 (conv.) | 1 to 3 days = 24–72 (conv.); midpoint 48, no median printed | WEGOVY (semaglutide) injection and tablets PI, Novo Nordisk, §12.3 | Revised: 6/2026 (effective 2026-06-18, v19) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=ee06186f-2aa3-4990-a760-757579d8f77b |
| 2a tirzepatide SC (Mounjaro) | ~5 days = 120 (conv.) | 8 to 72; midpoint 40, no median printed | MOUNJARO (tirzepatide) injection PI, Eli Lilly, §12.3 | Revised: 12/2026 (effective 2026-12-08, v42) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=d2d7da5d-ad07-4228-955f-cf7e355c8cc0 |
| 2b tirzepatide SC (Zepbound) | ~5–6 days = 120–144 (conv.) | median 24 (range 8 to 72) | ZEPBOUND (tirzepatide) injection PI, Eli Lilly, §12.3 | Revised: 12/2026 (effective 2026-12-09, v43) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=487cd7e7-434c-4925-99fa-aa80b1cc776b |
| 3a liraglutide SC (Victoza) | ~13 | 8 to 12; midpoint 10, no median printed | VICTOZA (liraglutide) injection PI, Novo Nordisk, §12.3 | Revised: 10/2025 (effective 2025-10-14, v31) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=5a9ef4ea-c76a-4d34-a604-27c5b505f5a4 |
| 3b liraglutide SC (Saxenda) | ~13 | 11 | SAXENDA (liraglutide) injection PI, Novo Nordisk, §12.3 | Revised: 6/2026 (effective 2026-02-25, v22) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=3946d389-0926-4f77-a708-0acb8153b143 |
| 4 dulaglutide SC (Trulicity) | ~5 days = 120 (conv.) | median 48 (range 24 to 72, at steady state) | TRULICITY (dulaglutide) injection PI, Eli Lilly, §12.3 | Revised: 11/2026 (effective 2026-11-17, v63) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=463050bd-2b1c-40f5-b3c3-0a04bb433309 |
| 5a semaglutide oral (Rybelsus; also Ozempic tablets) | ~1 week = 168 (conv.) | ~1 | RYBELSUS and OZEMPIC (semaglutide) tablets PI, Novo Nordisk, §12.3 | Revised: 1/2026 (effective 2026-01-30, v14) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=27f15fac-7d98-4114-a2ec-92494a91da98 |
| 5b semaglutide oral (Wegovy tablets) | ~1 week = 168 (conv.) | 1 | WEGOVY (semaglutide) injection and tablets PI, Novo Nordisk, §12.3 | Revised: 6/2026 (effective 2026-06-18, v19) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=ee06186f-2aa3-4990-a760-757579d8f77b |
| 6 orforglipron oral (Foundayo) | ~29 to 49; midpoint 39 | 4 to 8; midpoint 6, no median printed | FOUNDAYO (orforglipron) tablets PI, Eli Lilly, §12.3 | Revised: 7/2026 (effective 2026-07-29, v10) | https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=8ac446c5-feba-474f-a103-23facb9b5c62 |

No URL failed. All 9 DailyMed pages and all 9 SPL XML downloads returned HTTP 200.

---

## 1. Semaglutide subcutaneous injection (Ozempic; Wegovy injection)

### Ozempic
- **Document:** "OZEMPIC (semaglutide) injection, for subcutaneous use", full PI. Initial U.S. Approval: 2017.
  Labeler: Novo Nordisk Pharmaceutical Industries, LP. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 5/2026". SPL effective 2026-06-01, version 20, set id
  adec4fd2-6858-4c99-91d4-531f5f2a2d79.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=adec4fd2-6858-4c99-91d4-531f5f2a2d79 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/adec4fd2-6858-4c99-91d4-531f5f2a2d79.xml
- **tmax:** "Maximum concentration of semaglutide is reached 1 to 3 days post dose."
  The range is 24–72 h (conv.). The label prints no median, so the midpoint is 48 h.
- **Half-life:** "With an elimination half-life of approximately 1 week, semaglutide will be present in the
  circulation for about 5 weeks after the last dose." That is about 168 h (conv.).

### Wegovy injection
- **Document:** "WEGOVY (semaglutide) injection, for subcutaneous use / WEGOVY (semaglutide) tablets, for oral
  use", full PI. Initial U.S. Approval: 2017. Novo Nordisk. Section 12.3 Pharmacokinetics, subsection
  "Absorption – WEGOVY Injection".
- **Revision:** Highlights "Revised: 6/2026". SPL effective 2026-06-18, version 19, set id
  ee06186f-2aa3-4990-a760-757579d8f77b.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=ee06186f-2aa3-4990-a760-757579d8f77b ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/ee06186f-2aa3-4990-a760-757579d8f77b.xml
- **tmax:** "Maximum concentration of semaglutide is reached 1 to 3 days post dose." This is under
  "WEGOVY Injection". The range is 24–72 h (conv.), and the midpoint is 48 h because no median is printed.
- **Half-life:** "With an elimination half-life of approximately 1 week, semaglutide will be present in the
  circulation for about 5 to 7 weeks after the last injectable dose of 2.4 mg or 7.2 mg or oral dose of 25 mg."
  That is about 168 h (conv.).

**Same PK statements?** The tmax sentence and the "approximately 1 week" half-life are identical. Only the
washout clause differs: Ozempic says "about 5 weeks after the last dose", while Wegovy says "about 5 to 7
weeks after the last injectable dose of 2.4 mg or 7.2 mg or oral dose of 25 mg". Clearance is approximately
0.05 L/h in both labels (Ozempic: in type 2 diabetes; Wegovy: in overweight or obesity).

## 2. Tirzepatide subcutaneous injection (Mounjaro; Zepbound)

### Mounjaro
- **Document:** "MOUNJARO (tirzepatide) Injection, for subcutaneous use", full PI. Initial U.S. Approval:
  2022. Eli Lilly and Company. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 12/2026". SPL effective 2026-12-08, version 42, set id
  d2d7da5d-ad07-4228-955f-cf7e355c8cc0.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=d2d7da5d-ad07-4228-955f-cf7e355c8cc0 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/d2d7da5d-ad07-4228-955f-cf7e355c8cc0.xml
- **tmax:** "Following subcutaneous administration, the time to maximum plasma concentration of tirzepatide
  ranges from 8 to 72 hours." The label prints no median, so the midpoint is 40 h.
- **Half-life:** "The apparent population mean clearance of tirzepatide is 0.061 L/h with an elimination
  half-life of approximately 5 days, enabling once-weekly dosing." That is about 120 h (conv.).

### Zepbound
- **Document:** "ZEPBOUND (tirzepatide) Injection, for subcutaneous use", full PI. Initial U.S. Approval:
  2022. Eli Lilly and Company. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 12/2026". SPL effective 2026-12-09, version 43, set id
  487cd7e7-434c-4925-99fa-aa80b1cc776b.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=487cd7e7-434c-4925-99fa-aa80b1cc776b ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/487cd7e7-434c-4925-99fa-aa80b1cc776b.xml
- **tmax:** "Following subcutaneous administration, the median time (range) to maximum plasma concentration
  of tirzepatide is 24 hours (8 to 72 hours)." The median is printed: 24 h.
- **Half-life:** "The elimination half-life is approximately 5-6 days in patients with overweight or obesity,
  and in patients with OSA and obesity." That is about 120–144 h (conv.). Clearance: "approximately 0.06 L/h
  (CV% ~ 20%)".

**Same PK statements?** No. Both labels give the same tmax range (8–72 h), but only Zepbound prints a median
(24 h). Mounjaro gives the half-life as "approximately 5 days" and clearance as 0.061 L/h; Zepbound gives
"approximately 5-6 days" and about 0.06 L/h, in its own populations.

## 3. Liraglutide subcutaneous injection (Victoza; Saxenda)

### Victoza
- **Document:** "VICTOZA (liraglutide) injection, for subcutaneous use", full PI. Initial U.S. Approval:
  2010. Novo Nordisk. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 10/2025". SPL effective 2025-10-14, version 31, set id
  5a9ef4ea-c76a-4d34-a604-27c5b505f5a4.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=5a9ef4ea-c76a-4d34-a604-27c5b505f5a4 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/5a9ef4ea-c76a-4d34-a604-27c5b505f5a4.xml
- **tmax:** "Following subcutaneous administration, maximum concentrations of liraglutide are achieved at 8 to
  12 hours post dosing." The label prints no median, so the midpoint is 10 h.
- **Half-life:** "The mean apparent clearance following subcutaneous administration of a single dose of
  liraglutide is approximately 1.2 L/h with an elimination half-life of approximately 13 hours."

### Saxenda
- **Document:** "SAXENDA (liraglutide) injection, for subcutaneous use", full PI. Initial U.S. Approval:
  2010. Novo Nordisk Pharmaceutical Industries, LP. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 6/2026". The SPL is effective 2026-02-25, version 22, set id
  3946d389-0926-4f77-a708-0acb8153b143. The printed revision month is later than the SPL effective date;
  both are reported as found.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=3946d389-0926-4f77-a708-0acb8153b143 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/3946d389-0926-4f77-a708-0acb8153b143.xml
- **tmax:** "Following subcutaneous administration, maximum concentrations of liraglutide are achieved at 11
  hours post dosing." That is 11 h. In the drug-interaction text the label also says "C max of liraglutide
  (8-12 h)".
- **Half-life:** "The mean apparent clearance following subcutaneous administration of a single dose of
  liraglutide is approximately 0.9 to 1.4 L/h with an elimination half-life of approximately 13 hours,
  making liraglutide suitable for once daily administration."

**Same PK statements?** The half-life is the same (approximately 13 hours). tmax differs: Victoza says "8 to
12 hours" and Saxenda says "11 hours". Clearance differs too: Victoza says about 1.2 L/h and Saxenda says
0.9 to 1.4 L/h.

## 4. Dulaglutide subcutaneous injection (Trulicity)
- **Document:** "TRULICITY (dulaglutide) injection, for subcutaneous use", full PI. Initial U.S. Approval:
  2014. Eli Lilly and Company. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 11/2026". SPL effective 2026-11-17, version 63, set id
  463050bd-2b1c-40f5-b3c3-0a04bb433309.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=463050bd-2b1c-40f5-b3c3-0a04bb433309 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/463050bd-2b1c-40f5-b3c3-0a04bb433309.xml
- **tmax:** "Following subcutaneous administration, the time to maximum plasma concentration of dulaglutide at
  steady state ranges from 24 to 72 hours, with a median of 48 hours." The median is printed: 48 h, at
  steady state.
- **Half-life:** "The elimination half-life of dulaglutide was approximately 5 days." That is about 120 h
  (conv.). Clearance: "The apparent population mean clearance of dulaglutide was 0.142 L/h."
- **Brand pair:** none. Trulicity is the only US dulaglutide brand.

## 5. Semaglutide oral tablets (Rybelsus; also Ozempic tablets; Wegovy tablets)

### Rybelsus (combined label with OZEMPIC tablets)
- **Document:** "RYBELSUS (semaglutide) tablets, for oral use / OZEMPIC (semaglutide) tablets, for oral use",
  full PI. Initial U.S. Approval: 2017. Novo Nordisk Pharmaceutical Industries, LP. Section 12.3
  Pharmacokinetics. The current Rybelsus label is now a combined label that also covers OZEMPIC tablets
  (1.5 mg, 4 mg, 9 mg).
- **Revision:** Highlights "Revised: 1/2026". SPL effective 2026-01-30, version 14, set id
  27f15fac-7d98-4114-a2ec-92494a91da98. DailyMed's search listing showed "published Aug 19, 2026".
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=27f15fac-7d98-4114-a2ec-92494a91da98 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/27f15fac-7d98-4114-a2ec-92494a91da98.xml
- **tmax:** "Semaglutide maximum concentration was reached approximately 1-hour after oral administration of
  semaglutide tablets." That is about 1 h.
- **Half-life:** "Semaglutide elimination half-life is approximately one week with an absolute clearance of
  approximately 0.04 L/hour in patients with type 2 diabetes." That is about 168 h (conv.).

### Wegovy tablets
- **Document:** this is the same Wegovy PI as entry 1b, which covers both the injection and the tablets.
  Section 12.3, subsection "Absorption – WEGOVY Tablets". Revised: 6/2026. Set id
  ee06186f-2aa3-4990-a760-757579d8f77b. URL as in 1b.
- **tmax:** "Maximum concentration of semaglutide is reached 1 hour post dose." That is 1 h.
- **Half-life:** this is the shared Elimination sentence quoted in 1b: "With an elimination half-life of
  approximately 1 week, semaglutide will be present in the circulation for about 5 to 7 weeks after the last
  injectable dose of 2.4 mg or 7.2 mg or oral dose of 25 mg." That is about 168 h (conv.).

**Same PK statements?** The values match (about 1 h tmax and about one week half-life), but the wording
differs. Rybelsus says "approximately 1-hour", while Wegovy tablets say "1 hour". The Rybelsus label adds an
absolute clearance of about 0.04 L/hour in type 2 diabetes. Bioavailability also differs: Rybelsus is 0.4%
to 1%, Ozempic tablets are 1% to 2%, and Wegovy tablets are approximately 1% to 2%.

## 6. Orforglipron oral (approved: FOUNDAYO)
An approved US label does exist.
- **Document:** "FOUNDAYO (orforglipron) tablets, for oral use", full PI. Initial U.S. Approval: 2026. Eli
  Lilly and Company. Section 12.3 Pharmacokinetics.
- **Revision:** Highlights "Revised: 7/2026". SPL effective 2026-07-29, version 10, set id
  8ac446c5-feba-474f-a103-23facb9b5c62.
- **URLs read:** https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=8ac446c5-feba-474f-a103-23facb9b5c62 ;
  https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/8ac446c5-feba-474f-a103-23facb9b5c62.xml
- **tmax:** "Maximum concentration of orforglipron is reached 4 to 8 hours post dose." The label prints no
  median, so the midpoint is 6 h. On food, the label says: "The t max and t 1/2 were unchanged."
- **Half-life:** "The elimination half-life is approximately 29 to 49 hours after an oral dose." The label
  prints no single value, so the midpoint is 39 h. Clearance: "The mean systemic clearance of orforglipron is
  7.15 L/hour."
- **Brand pair:** DailyMed lists only one orforglipron label (FOUNDAYO).

## Method and failures
- DailyMed search API: `https://dailymed.nlm.nih.gov/dailymed/services/v2/spls.json?drug_name=<brand>`, for
  ozempic, wegovy, mounjaro, zepbound, victoza, saxenda, trulicity, rybelsus and orforglipron. I always chose
  the manufacturer's own label (Novo Nordisk or Eli Lilly), not repackager labels such as A-S Medication
  Solutions.
- Failed URLs: none. accessdata.fda.gov and ema.europa.eu were not consulted, because every product had a
  current US label on DailyMed.
