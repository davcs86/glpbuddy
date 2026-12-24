glpbuddy is careful with its words and weak on the moments when something goes wrong. The next dose is the first thing on Home, every figure of the level carries the sentence that it is an estimate, and nothing grades the person. The failures and the long forms need work.

What matters most:

- The record can be wrong without a word: a second tap stores a dose twice, a dose whose answer was lost is told as not saved (GB-01), and after the session has ended a dose that was lost is announced as logged (GB-69).
- A lost connection throws people out: page forms lose their typing, and a sheet that cannot open takes the page with it (GB-02, GB-04). On Log dose a failed save is told out of sight (GB-71).
- Log dose asks for the site twice, puts Save a screen and a half away, and loses its sheet when Home's form is refused (GB-03, GB-07). Nothing says when the last dose was (GB-70).
- Two medications share one black in the level chart, and Insights hides its results on a phone (GB-09, GB-12).
- The menu is a flat list of up to nineteen entries, and Home is one column on a desktop (GB-10, GB-11).

Keep: the estimate sentences, every chart's numbers as text, the late-or-early question, the sheets that hold every value after a failure, the plain weight words, and the dark theme.

**Progress.** 91 of the 92 findings are fixed: 28 on kit 1.4.1, 46 with the upgrade to kit 1.7.0, and 17 after the owner had said yes to all eleven questions below on 2026-12-24. Of GB-65, Users as a tab waits for the kit's next version. GB-91, a line that says what a role allows, is put off with KIT-32. Each finding says what was built, and what is left of it. While the fixes were made and checked, more faults of saving were found and fixed: a corrected dose could move when the time zone had been changed on another device, a schedule step after an empty one stored the values of the next, without JavaScript an amount could be saved for another medication than the one it was drawn for, and nobody whose account is linked to single sign-on could confirm erasing their record.

The pictures under "after" show every screen at 390 and 1280 px in light and dark. The points above describe the app as it was before the fixes.

Questions for the owner, answered yes to all on 2026-12-24 and built. After each stands what the answer changes.

1. May Home and Log dose show "Last dose today 09:54 · 0.25 mg" (GB-70)? Yes; without it nothing there tells a person without a schedule whether the dose is in.
2. May the app say "This entry was deleted on another device" (GB-04)? Yes; without it the design's "Someone deleted this entry" stands, to the only person who can open the record.
3. May an account without a role read that it has none (GB-05)? Yes; without it Home says that it manages people.
4. May the menu follow the new order and say "Injection sites" and "Your recap" (GB-11, GB-15), and may an administrator keep Home and have Users as a tab (GB-65)? Yes to both; without it the navigation stays and only the icons and "Estimated level" come.
5. May "Since the start" become "All" on Weight and Insights and the segments be as wide as their words, against COMPONENTS 7 (GB-17), and may the bars and the open "…" leave Insights (GB-20)? Yes to all; without it the control stays on three lines and the bars stay beside "Per week".
6. May a catalogue medication show Archive or Delete in place of Edit, and its colour leave medications.md (GB-25)? Yes; without it Edit opens a sheet with nothing to edit.
7. May four lines be reworded: a late dose on Medications, a goal that is passed, a due day a week away, 0 days after a dose (GB-23, GB-28, GB-29, GB-46), and may labels carry the unit, "Amount (mg)" (GB-26)? Yes, the due day first: without it a dose can be read as due a week early. Without an answer the words stay.
8. May Restore and Skip say what they do not bring back (GB-36)? Yes; without it Restore is silent about the paused schedule and Skip about being final. A method that takes back a skip can wait.
9. May Notifications say what ntfy is, and that a new topic needs a new subscription (GB-40, GB-73)? Yes; without it reminders can stop unnoticed.
10. May the curves of Level be told apart by tone, shape and number in place of the colour slots of spec 7.1 and 8.3 (GB-09), and may the planned lines and the line about the half-life name the medication (GB-72, GB-43)? Yes to all; without it the colours and words stay, and two medications cannot be told apart.
11. May a page after erasing say that it worked (GB-33)? Yes; without it the person lands on the sign-in page.

Not covered: real devices, Safari, screen readers, a push message or an ntfy message that arrives, single sign-on, the content of the PDFs, and whether a new tab shares the sign-in with the installed app on an iPhone (GB-69). The rate limit of sign-in was answered in the browser, and the failures of the service came from a copy of the UI with its API cut off. Three outcomes were opened by their address: a running export, a failed single sign-on before erasing, and a finished erase by an administrator. Not reached: the toast after changing single sign-on, and a server without push. All data is synthetic.
