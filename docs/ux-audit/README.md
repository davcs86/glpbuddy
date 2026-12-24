# glpbuddy UX audit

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

## Tracker

| Severity | open | fixed | kit | deferred | rejected | total |
|---|---|---|---|---|---|---|
| critical | 0 | 4 | 0 | 0 | 0 | 4 |
| major | 0 | 19 | 0 | 0 | 0 | 19 |
| minor | 0 | 57 | 0 | 0 | 0 | 57 |
| polish | 0 | 11 | 0 | 1 | 0 | 12 |

## Consolidated: one cause, several screens

| Finding | Owner | Screens | Same cause as |
|---|---|---|---|
| [GB-01](README.md#gb-01) A second tap on Save stores the entry twice, and a dose whose answer was lost is told as not saved | tenant | 10 | KIT-61, KIT-67 |
| [GB-02](README.md#gb-02) When the service or the connection fails, a form on a page takes the page and the typing with it | tenant | 8 | - |
| [GB-03](README.md#gb-03) A refused Log dose from Home closes its sheet and leaves Home | tenant | 1 | KIT-65 |
| [GB-06](README.md#gb-06) On a long form the answer to Save appears out of sight | tenant | 3 | - |
| [GB-07](README.md#gb-07) Log dose asks for the site twice, and Save is a screen and a half away | tenant | 6 | - |
| [GB-08](README.md#gb-08) The circles of the body drawing run into each other | tenant | 8 | - |
| [GB-10](README.md#gb-10) Home is one column on a desktop, against its page spec | tenant | 8 | - |
| [GB-11](README.md#gb-11) The menu is one flat list of up to nineteen entries | tenant | 6 | KIT-05, KIT-25 |
| [GB-12](README.md#gb-12) On a phone and a tablet the tables of Insights hide the figures they are for | tenant | 3 | - |
| [GB-13](README.md#gb-13) Erase does not offer a copy first | tenant | 3 | - |
| [GB-14](README.md#gb-14) Pages start at two different left edges on a desktop | tenant | 11 | - |
| [GB-15](README.md#gb-15) Menu names and page titles differ | tenant | 6 | - |
| [GB-16](README.md#gb-16) Filters need a second press, on a button with the name of the filter | tenant | 8 | - |
| [GB-17](README.md#gb-17) The range control breaks into two and three lines on a phone | tenant | 12 | - |
| [GB-18](README.md#gb-18) Chart labels run into each other and out of the chart | tenant | 3 | - |
| [GB-19](README.md#gb-19) Small tables wrap or cut their last column on a phone | tenant | 3 | - |
| [GB-20](README.md#gb-20) The bars of Insights have no heading, and an open period ends in "…" | tenant | 3 | - |
| [GB-21](README.md#gb-21) Every row carries the full date with the year | tenant | 6 | - |
| [GB-22](README.md#gb-22) Rows that open an entry do not look as if they did | tenant | 5 | - |
| [GB-26](README.md#gb-26) Units and limits stand under the fields instead of beside them | tenant | 7 | - |
| [GB-27](README.md#gb-27) Log dose does not say of what | tenant | 5 | - |
| [GB-30](README.md#gb-30) Profile explains the time zone and the units after the daily targets | tenant | 3 | - |
| [GB-31](README.md#gb-31) Three choices of unit take seven rows | tenant | 4 | - |
| [GB-34](README.md#gb-34) Refusals are drawn in four ways | tenant | 8 | - |
| [GB-36](README.md#gb-36) Water and names offer no Undo, and Restore does not say that the schedule stays paused | tenant | 5 | - |
| [GB-37](README.md#gb-37) Toasts pile up on Intake and Notifications | tenant | 3 | - |
| [GB-39](README.md#gb-39) Remove falls onto a line of its own, indented | tenant | 8 | - |
| [GB-40](README.md#gb-40) Notifications has two filled buttons and never says what ntfy is | tenant | 5 | - |
| [GB-41](README.md#gb-41) Four empty pages stop without a next step or a word | tenant | 4 | - |
| [GB-42](README.md#gb-42) The messages at the top of a form do not lead to their fields | tenant | 6 | KIT-50, KIT-09 |
| [GB-44](README.md#gb-44) A toast does not always repeat the name of the action | tenant | 3 | - |
| [GB-45](README.md#gb-45) Dots are left over where a row wraps | tenant | 4 | - |
| [GB-46](README.md#gb-46) "0 days after a dose" for the same day | tenant | 3 | - |
| [GB-47](README.md#gb-47) Straight and typographic apostrophes are mixed | tenant | 4 | - |
| [GB-48](README.md#gb-48) The list of medications mixes brands with lower-case substances | tenant | 3 | - |
| [GB-49](README.md#gb-49) On a phone and a tablet no action of a user row is on screen | kit | 5 | KIT-01 |
| [GB-50](README.md#gb-50) A refused Disable of the last administrator is not seen | kit | 1 | KIT-33 |
| [GB-51](README.md#gb-51) There is no error page: 404, 403, 500 and 503 are bare text | kit | 17 | KIT-03 |
| [GB-52](README.md#gb-52) In the light theme the current page is not marked in the side navigation | kit | 6 | KIT-04 |
| [GB-53](README.md#gb-53) Navigation entries without an icon leave a hole | kit | 5 | KIT-05 |
| [GB-54](README.md#gb-54) Kit pages and form pages do not use the design's page widths | kit | 6 | KIT-06 |
| [GB-55](README.md#gb-55) The submit label of Change single sign-on overflows its button | kit | 1 | KIT-07 |
| [GB-56](README.md#gb-56) Sign-in and rate limit do not use the fixed sentences | kit | 2 | KIT-11 |
| [GB-57](README.md#gb-57) Sign in clears the password when the service was the problem | kit | 1 | KIT-49 |
| [GB-58](README.md#gb-58) A blank sign-in is refused by the browser's bubble | kit | 1 | KIT-48 |
| [GB-59](README.md#gb-59) Add user tells one problem at a time, and the action changes its name | kit | 2 | KIT-22, KIT-12 |
| [GB-60](README.md#gb-60) A username that is taken is refused at the top of the form | kit | 1 | KIT-35 |
| [GB-61](README.md#gb-61) Change password does not say which password is wrong | kit | 1 | KIT-36 |
| [GB-62](README.md#gb-62) The signed-in devices cannot be told apart | kit | 1 | KIT-63 |
| [GB-63](README.md#gb-63) Titles stand at two heights, with a wide gap under them | kit | 5 | KIT-14, KIT-15, KIT-16 |
| [GB-64](README.md#gb-64) The title of a sheet and its Close button are not on one line | kit | 7 | KIT-13 |
| [GB-65](README.md#gb-65) An administrator has a tab bar with one tab and no way back to Home | tenant | 5 | KIT-24 |
| [GB-66](README.md#gb-66) Roles draws cards inside a table | kit | 1 | KIT-19 |
| [GB-67](README.md#gb-67) Toasts differ in height and in their full stop | kit | 3 | KIT-40 |
| [GB-68](README.md#gb-68) From 768 px a toast is centred on the window, not on the page | kit | 5 | KIT-62 |
| [GB-69](README.md#gb-69) After the session has ended, a save that was lost is announced as "Dose logged" | tenant | 1 | KIT-66 |
| [GB-70](README.md#gb-70) Nothing beside Log dose says when the last dose was | tenant | 4 | - |
| [GB-71](README.md#gb-71) A failed save on a long form is told out of sight | kit | 1 | KIT-64 |
| [GB-79](README.md#gb-79) The error summary is drawn unlike the design | kit | 14 | KIT-10 |
| [GB-80](README.md#gb-80) A user with no role shows an empty cell | kit | 1 | KIT-17 |
| [GB-81](README.md#gb-81) The names of groups are grey beside bold field names | kit | 8 | KIT-20 |
| [GB-82](README.md#gb-82) Reset password lays its buttons out unlike other sheets | kit | 2 | KIT-21 |
| [GB-83](README.md#gb-83) Home spends a line on "Signed in as", and an administrator's Home says the app's name twice | tenant | 5 | KIT-23 |
| [GB-84](README.md#gb-84) The current tab is marked by colour alone, and More never | kit | 7 | KIT-31 |
| [GB-85](README.md#gb-85) One thing has several names | kit | 3 | KIT-37 |
| [GB-86](README.md#gb-86) A failed save on a page is told in a toast that leaves | kit | 1 | KIT-38 |
| [GB-87](README.md#gb-87) A field says its rule twice when it is broken | kit | 2 | KIT-43 |
| [GB-88](README.md#gb-88) Buttons change sides between dialogs and sheets | kit | 1 | KIT-45 |
| [GB-89](README.md#gb-89) Words from the code on people's screens | kit | 2 | KIT-46 |
| [GB-90](README.md#gb-90) The kit's refused forms have no summary | kit | 3 | KIT-50 |
| [GB-91](README.md#gb-91) Nothing says what a role allows where it is given | kit | 2 | KIT-32 |
| [GB-92](README.md#gb-92) The text in the charts shrinks on a narrow phone and with large text | tenant | 11 | - |

## Critical

### GB-01

**A second tap on Save stores the entry twice, and a dose whose answer was lost is told as not saved** · state · this repository · **fixed**

- **Seen:** While a save is on its way the button stays enabled, has no aria-busy and looks as before. With the answer held back by 1.5 s, two taps on Save stored two doses and two weights in the real service. With the answer dropped after the dose was stored, the sheet says "Something went wrong on our side and this wasn't saved. Try again in a moment." (dose-lost-answer); Save again, as it says, stored a second dose. The same comes when the API does not answer within 5 s (read in the code). Without JavaScript two presses are two posts.
- **Why it matters:** A dose recorded twice is a false health record: it raises the estimated level, uses up a step of the plan and goes into the PDF for the care team. On a slow phone connection a second tap is normal. DESIGN 8.2: "the control shows its busy state until the server answers".
- **Fix:** The kit's release and the upgrade come first. 1. savedInSheet uses the kit's once(submit) (KIT-61) and saveFailure(result, online) (KIT-67), with navigator.onLine read at the press and signed out (GB-69) checked first. The forms with a submit of their own do the same: Profile, Injection sites, Your own names, Notifications, Restore on Medications, Not now on Weight, the water buttons, and Welcome, which gets a use:enhance. 2. Loading again goes through the kit's loadAgain() (KIT-67). Called by the actions whose success refreshes their page: the water buttons, Restore, Not now, Notifications, and adding or removing a name. Called for the page under a sheet, Profile too, when the sheet closes, by Back as well, and any save in it got no answer or entry_already_saved, whatever its alert says by then. Not called by a form of RecordSheet's list that is open as a page, nor by Profile's own Save, Injection sites, Welcome and renaming a name: their values and their key stay. 3. The four Log methods are marked own_idempotency_key = {}; no message changes. The handler reads Idempotency-Key: without it the entry is stored as today; a key outside ^[A-Za-z0-9_-]{22,64}$ (constants.go) is invalid_argument. 4. A migration adds a nullable submission_key to doses, weights, side_effects and intakes, unique per person. The effects of one save share a key, so that index also holds coalesce(effect, type_id). export.go leaves the column out; kitTables lists the kit's idempotency_keys. 5. The write's transaction (LogWeight and LogIntake need inTx) first reads the rows with the key. None: it stores. The same values, and the same set of effects: it answers with those rows and writes nothing. Else rpc.Refuse(failed_precondition, "entry_already_saved"), and the form keeps its values and says, from DESIGN 8.2, "This was already saved, with the values from before your change. You can change it in the list." 6. load makes the key, a hidden field carries it; the action sends it as the header and gives it back with every refusal and failure; for that the four actions return fail(status, …) with the values and the key where they throw today, so that the form comes back without JavaScript too. A form with typed values keeps it until its save is stored, also when its data loads again. A stored save brings a new key at once. 7. Each water button has a form and a key of its own, kept only until the page has loaded again and shows what is stored. It sends no time; its action treats entry_already_saved as saved. MCP clients send no key, so a retry there can store twice.
- **Code:** ui/src/lib/sheet.ts (savedInSheet, OFFLINE, SERVER_ERROR); ui/src/lib/server/doses.ts:186; ui/src/lib/components/RecordSheet.svelte (onClose); proto/glpbuddy/v1/glpbuddy.proto:82,172,213,251; api/internal/store/doses.go:54, weights.go:56, sideeffects.go:91, intakes.go:36, export.go:104 (exportColumns), migrations/; api/internal/constants/constants.go; api/internal/service/service_test.go:607 (kitTables); ui/src/routes/(app)/doses/new, weight/new, side-effects/new, intake/new (+page.server.ts, +page.svelte); ui/src/routes/(app)/intake/+page.server.ts:50 (quick), +page.svelte:42; ui/src/routes/(app)/medications/+page.svelte:82, weight/+page.svelte:44, +page.svelte:35
- **Same cause as:** KIT-61, KIT-67
- **Resolution:** Built. A form keeps one key until its entry is stored, and the service stores one entry per key: a second tap, or Save again after a lost answer, adds nothing. With other values the app says that the entry was already saved.
- **Screens:** [Log dose sheet, scrolled to Save](screens/dose-log-end/README.md), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md), [Add weight sheet](screens/weight-add/README.md), [Add protein sheet](screens/intake-add/README.md), [Log side effect sheet, scrolled to Save](screens/side-effect-log-end/README.md), [Add medication sheet, one chosen](screens/medication-add-chosen/README.md), [Turn on maintenance sheet](screens/maintenance-on/README.md), [Schedule sheet, scrolled to Save](screens/schedule-edit-end/README.md), [Edit dose sheet](screens/dose-edit/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Log dose: the dose is stored, but the answer is lost](screens/dose-lost-answer/README.md)

### GB-49

**On a phone and a tablet no action of a user row is on screen** · usability · kit · **fixed**

- **Seen:** Users shows 358 of 610 px at 390 px and 511 of 610 at 768. Roles, Reset password and Disable are to the right of the edge; scrolled there, the name is gone.
- **Why it matters:** The administrator cannot see that the actions exist, and then cannot see whom they act on.
- **Fix:** Rows in one card (COMPONENTS 15 already asks for it), one native disclosure per user, so it works without JavaScript. Closed: username 15/600, a muted line with the roles and "Single sign-on" where it applies, a Disabled badge only when disabled. Open: Roles, Reset password, Change single sign-on, Unlink single sign-on and Disable or Enable as a wrapping row of 48 px sm buttons under the name. The same at every width: one more click on a desktop, in exchange for a list that can be read. Roles, passwords and Unlink keep their sheets and dialog, and focus returns to the button in the open row; Disable keeps its toast with Undo. Collapsible gets a row form without border, radius or fill of its own, with a hairline between rows (adds to COMPONENTS 5), so that no card stands in a card.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte
- **Same cause as:** KIT-01
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Users](screens/admin-users/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light), [Toast: a user disabled, with Undo](screens/users-toast-disabled/README.md) (phone-390-light, phone-390-dark, tablet-768-light), [Toast: after Undo](screens/users-toast-undone/README.md) (phone-390-light, phone-390-dark, tablet-768-light), [Toast: User added](screens/users-toast-added/README.md) (phone-390-light, phone-390-dark, tablet-768-light), [Toast: Password reset](screens/users-toast-password/README.md) (phone-390-light, phone-390-dark, tablet-768-light)

### GB-50

**A refused Disable of the last administrator is not seen** · state · kit · **fixed**

- **Seen:** morgan is far down the list. The refusal is drawn at the top of the page, outside the screen, and the row does not change.
- **Why it matters:** The administrator believes that it worked, or that the button is broken.
- **Fix:** With KIT-01 the action is in the open row, so the refusal is an alert in that row, above the buttons, and the row is scrolled into view if it is not. Without JavaScript the page returns with that row open.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte:336
- **Same cause as:** KIT-33
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Users, the last administrator cannot be disabled](screens/users-err-last-admin/README.md)

### GB-69

**After the session has ended, a save that was lost is announced as "Dose logged"** · state · this repository · **fixed**

- **Seen:** Log dose is open and the session ends. Save sends the person to the sign-in page, and after signing in Home says "Dose logged". No dose was stored: the newest one in Timeline is still that of 19 December. The same with Add weight: "Weight added", and no entry. Tried against the real service; the picture is the moment after signing in.
- **Why it matters:** The person has a confirmation for a dose that is not in the record, and the typing is gone. The estimate, the plan and the PDF for the care team go on without it, or the dose is taken again. A session ends after 30 days without use, on an account with the administrator's role 12 hours after signing in, and when the device is signed out from another one.
- **Fix:** savedInSheet takes every redirect for a success. It and the forms on pages (GB-02) use the kit's saveFailure and its check before the next Save (KIT-66) in place of their own sentences. A redirect to /login or a 401: the sheet and every value stay, and the alert says "You've been signed out, so this wasn't saved. Sign in, then save again.", with Sign in in a new tab. The next Save first asks GET /api/session who is signed in. Nobody: the same alert. The same person: the save goes on. Somebody else: nothing is sent, and the alert says "Someone else is signed in on this device." with Reload; without that check one person's dose would go into another person's record. Two end-to-end tests: drop the cookie, save, no toast and the sheet still open; sign in as somebody else, save, nothing sent.
- **Code:** ui/src/lib/sheet.ts (savedInSheet: history.back() for any result that is not a failure)
- **Same cause as:** KIT-66
- **Resolution:** Built with tenant kit v1.7.0. An ended session is told as one, the form keeps its values, and nothing is announced as saved.
- **Screens:** [Toast: Dose logged, after signing in again, though no dose was stored](screens/session-ended-toast/README.md)

## Major

### GB-02

**When the service or the connection fails, a form on a page takes the page and the typing with it** · state · this repository · **fixed**

- **Seen:** Save on Profile, Injection sites and Your own names, +250 ml on Intake, Remove on Notifications and Download PDF on Export replace the app with a bare "503 The service is not responding, try again soon". Offline, Profile and Injection sites become "500 Internal Error". Profile loses ten fields of typing. The same failure in a sheet keeps the sheet and every value (weight-err-server, weight-add-offline).
- **Why it matters:** DESIGN 8.2: offline and server error keep the typed values. The person cannot tell whether anything was saved, and has to type it all again.
- **Fix:** Handle result.type "error" in these forms: the page and every value stay, and an Alert with role="alert" stands beside the pressed button until the next submit. Not a toast: outside a sheet failedSave is a plain toast that leaves after 6 s, and these pages do not use FormFrame, so KIT-38 does not reach them. A save takes its sentence from saveFailure, as in GB-01. Download PDF and Download my data save nothing and say the two sentences of KIT-11; Export fetches the file and shows them in its card when the answer is not a file. A 404 is not a failed service: a device that is gone already counts as removed, and a name that is gone leaves the list.
- **Code:** ui/src/routes/(app)/profile/+page.svelte:26; ui/src/routes/(app)/sites/+page.svelte:39; ui/src/routes/(app)/side-effects/names/+page.svelte:34,62; ui/src/routes/(app)/intake/+page.svelte:42; ui/src/routes/(app)/notifications/+page.svelte (after); ui/src/routes/(app)/export/+page.svelte:17,49
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Profile, saved while the API is down](screens/profile-err-server/README.md), [Profile, saved with no connection](screens/profile-err-offline/README.md), [Injection sites, saved while the API is down](screens/sites-err-server/README.md), [Injection sites, saved with no connection](screens/sites-err-offline/README.md), [Your own names, added while the API is down](screens/names-err-server/README.md), [Intake, a quick add of water while the API is down](screens/intake-err-server/README.md), [Notifications, a device removed while the API is down](screens/notifications-err-server/README.md), [Export, the PDF asked for while the API is down](screens/export-err-server/README.md)

### GB-03

**A refused Log dose from Home closes its sheet and leaves Home** · state · this repository · **fixed**

- **Seen:** Log dose on Home opens /doses/new?medication=… in a sheet. When the server refuses the amount, the sheet disappears and the form comes back as a page of its own at /doses/new. From Timeline the same refusal stays in the sheet (dose-log-refused-sheet). The cause is in the app's own helper: update() goes to the address the form was posted to when it differs from the one shown, and /doses/new differs from /doses/new?medication=….
- **Why it matters:** It happens on the main job of the app, from its first button. DESIGN 4.3: a refused save stays in the sheet with its values. The person looks for Home and finds a form with "‹ Timeline" above it.
- **Fix:** While a sheet is open, savedInSheet applies a refusal with update({ reset: false, navigate: false }): it stays in the sheet, whatever the address is. That covers every sheet of the app; the kit cures the same fault in savedAs (KIT-65). One end-to-end test: refuse from Home, the dialog is still there.
- **Code:** ui/src/lib/sheet.ts (savedInSheet: update({ reset: false })); ui/src/routes/(app)/doses/new/+page.svelte:16
- **Same cause as:** KIT-65
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Log dose from Home, refused: the sheet is gone](screens/dose-log-refused/README.md)

### GB-04

**A sheet that cannot open replaces the page with an error** · state · this repository · **fixed**

- **Seen:** Add weight tapped with no connection gives "500 Internal Error" in place of the whole app; with the service down, a bare 503. Nothing was typed and the page behind was fine. An entry that was deleted on another device ends in the same way when its row is tapped, and when it is saved from an open sheet the alert says "Something went wrong on our side" (both read in the code).
- **Why it matters:** A phone loses its connection often. The words blame the server for a missing connection, and the page the person was reading is gone.
- **Fix:** When preloadData answers with an error, inSheet keeps the page and an Alert with role="alert" stands beside the pressed button or row until the next try, with the two sentences of KIT-11 (GB-02). A 404 is told apart before that, on opening and on saving: "This entry was deleted on another device." and "This entry was deleted on another device, so it can't be saved.", and the list is read again. DESIGN 8.2 has "Someone deleted this entry" for this, which would frighten the only person who can open the record. A redirect is still followed. Owner question: may the app say these two sentences about an entry deleted on another device in place of DESIGN 8.2's "Someone deleted this entry"?
- **Code:** ui/src/lib/sheet.ts (inSheet, openInSheet: goto(href); savedInSheet: SERVER_ERROR)
- **Resolution:** Built the kit’s way: a sheet that cannot open leaves the page as it is, and a toast says so with Try again. An entry that is gone says "This entry was deleted on another device." when it is opened and "…, so it can’t be saved." when it is saved, and the list is read again (owner, 2026-12-24). The finding asked for an alert beside the row.
- **Screens:** [Add weight, opened with no connection](screens/sheet-err-offline/README.md), [Add weight, opened while the API is down](screens/sheet-err-open/README.md)

### GB-05

**An account with no role is told that it manages people** · content · this repository · **fixed**

- **Seen:** jordan has no role. Home says "This account manages people. It has no record of its own." and offers Manage people, which answers 403. Every account without the member role gets the administrator's text.
- **Why it matters:** The first screen of a new person whose role was forgotten says something untrue and leads to a refusal. Nothing tells them to ask the administrator.
- **Fix:** A third mode for an account that is neither member nor admin: "This account has no role yet. Ask an administrator to give you one." and no button. The manager text shows only to an account that can read users (tenantkit_users:read). Owner question: may Home say "This account has no role yet. Ask an administrator to give you one."?
- **Code:** ui/src/routes/(app)/+page.server.ts:42; ui/src/routes/(app)/+page.svelte:18-27
- **Resolution:** Built as written (owner, 2026-12-24).
- **Screens:** [Home, an account with no role](screens/home-no-role/README.md), [An account with no role opens Timeline](screens/no-access-role/README.md)

### GB-06

**On a long form the answer to Save appears out of sight** · state · this repository · **fixed**

- **Seen:** On a phone Save on Profile is 1,835 px down the page. After a save the word "Saved" stands 1,353 px above the screen. A blank name puts "Enter your name" 1,201 px above it, and the focus stays on Save. On Add medication as a page the refusal "Archive one to add another" is 1,488 px above.
- **Why it matters:** A refused save looks like a tap that did nothing, or like a save. The person leaves with the time zone or the goal unchanged, and due times follow the time zone.
- **Fix:** Success on Profile and Injection sites becomes a toast, "Profile saved" and "Sites saved", as every other save. A refusal moves the focus to the first field with a message, which scrolls it into view (PATTERNS P1). This follows KIT-50: today FormErrorSummary takes the focus itself, and from the kit's next release it leaves it to the first refused field, so the summary is added to Profile with that release and not before. A refusal without a field stands beside the button and takes the focus.
- **Code:** ui/src/routes/(app)/profile/+page.svelte:20-40; ui/src/routes/(app)/medications/new/+page.svelte:61-64
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Profile, right after Save](screens/profile-saved/README.md), [Profile, refused](screens/profile-refused/README.md) (phone-360-light, phone-390-light, phone-390-dark, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add medication, a ninth one, refused by the server](screens/medication-err-limit/README.md)

### GB-07

**Log dose asks for the site twice, and Save is a screen and a half away** · usability · this repository · **fixed**

- **Seen:** The form is 1,537 px high in a 775 px sheet: a 400 px drawing, then "Not sure", then the same sites as a list of 60 px rows, then "Not sure" again. With several medications it is 2,044 px. The drawing itself never says in words which site is chosen.
- **Why it matters:** This is the most frequent job, and amount, date, time and site are already filled in, so most people need only Save. They scroll past eight choices they have just seen.
- **Fix:** Under the drawing one line names the choice: "Abdomen, upper left · last used 13 Nov 2026 · Next". Once JavaScript runs the radio list folds into a disclosure "All sites as a list"; without it the list stays open and is the control. "Not sure" stays beside the drawing and in the list, as dose.md asks. That takes about 500 px out.
- **Code:** ui/src/lib/components/BodyMap.svelte (select mode); ui/src/lib/components/DoseForm.svelte
- **Resolution:** Built. The list of sites folds once JavaScript runs and stays open without it. The line under the drawing names the chosen site.
- **Screens:** [Log dose sheet](screens/dose-log/README.md), [Log dose sheet, scrolled to Save](screens/dose-log-end/README.md), [Log dose sheet, several medications](screens/dose-log-several/README.md), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md), [Edit dose sheet](screens/dose-edit/README.md), [Log dose from Timeline, refused in the sheet](screens/dose-log-refused-sheet/README.md)

### GB-08

**The circles of the body drawing run into each other** · visual · this repository · **fixed**

- **Seen:** With the arms shown, the circle of each upper arm covers the edge of the abdomen circle beside it, and on Injection sites it cuts the word "Next" to "Nex". "Next" fills its own circle from edge to edge. In the 300 px drawing the arm site is at (88, 125) and the abdomen site at (122, 135): 35 px apart for two circles of 44 px. In the form the drawing hangs on the left of a 358 px column, on a desktop page at the left of 920 px, while on Injection sites it is centred.
- **Why it matters:** The drawing is the one picture of the app, and the word it exists for is the one that is cut. Where two targets overlap, a tap near the edge picks the wrong arm or side.
- **Fix:** Moving the circles on the present outline is not enough: no point of the drawn upper arm is 52 px from both abdomen sites. Redraw the outline with the arms held away from the body, then place the sites so that no two are closer than 52 px (circles of 44 px, 8 px between them), for example arms at x 66 and 234, abdomen and thighs at x 124 and 176. Mark the suggested site with a filled ring and write "Next" outside its circle: above it, for the lower abdomen and the thighs below it. Centre the drawing in both places (it needs justify-self-center inside the radio group's grid).
- **Code:** ui/src/lib/components/BodyMap.svelte (drawing, sites positions); ui/src/lib/dose.ts (positions)
- **Resolution:** Built. The circles keep 44 px at 200 % text, so they do not touch there either.
- **Screens:** [Injection sites](screens/sites/README.md), [Injection sites, none used yet](screens/sites-unused/README.md), [Injection sites, all switched off, refused](screens/sites-refused/README.md), [Log dose sheet](screens/dose-log/README.md), [Log dose sheet, several medications](screens/dose-log-several/README.md), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md), [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md), [Edit dose sheet](screens/dose-edit/README.md)

### GB-09

**Two medications share one black in the level chart** · visual · this repository · **fixed**

- **Seen:** Zepbound and the compounded semaglutide are two solid black lines with two identical black dots in the legend. The colour of slot 1 is 100 % of the text colour, of slot 2 it is 92 %.
- **Why it matters:** The chart cannot be read: nobody can say which line is which medication. Spec 8.3 asks for one series per medication, in its colour slot and with its name.
- **Fix:** Dashes stay for the planned part (spec 8.2). Each series gets three marks. A tone, spread over the series drawn and not over eight fixed slots. A filled marker shape at its logged doses, at most one per 40 units of width so that daily doses do not fill the line; the ring stays for side effects. A number, 12 px, at the end of its curve and before its name in the legend, under Now and under Planned. One series has no number. The number stands 4 units right of the end. A curve with a plan ends at the right edge, where the margin R grows from 6 to 24 units. A curve without one ends at now (GB-74): its number stands inside the plot, right of the now line, on a backing in the card's colour. Numbers closer than 12 units are pushed apart in the order of their curves, and a hairline joins a moved number to its end. Eight take 96 of the 162 units of the plot; Home's small chart has 92 and grows by 12 when there are eight. With eight the greys are too close in either theme: the number tells the lines apart, the shape helps to follow one, and the table under the chart has the figures by name. A long name does not fit at the line's end at 390 px. Without an answer the colours stay as they are, and the number and the markers are not built. Owner question: may the curves of Level be told apart in this way in place of the eight colour slots of spec 7.1 and 8.3?
- **Code:** ui/src/lib/components/LevelChart.svelte:61-63 (colour), the legend; ui/src/routes/(app)/level/+page.svelte (Now, Planned)
- **Resolution:** Built as written (owner, 2026-12-24).
- **Screens:** [Estimated level, several medications](screens/level-several/README.md), [Home, several medications, a dose due and a question](screens/home-busy/README.md)

### GB-10

**Home is one column on a desktop, against its page spec** · layout · this repository · **fixed**

- **Seen:** At 1280 and 1920 px Home is a 720 px column against the side navigation with nothing to its right, 1,795 px high at 1280 px. home.md: "Wide layout: left = Next dose, Suggested site, Latest entries; right = Estimated level, Weight, Today". The level chart uses about half of its card.
- **Why it matters:** The page made for one look needs two and a half screens of scrolling beside an empty half. DESIGN 2.1 (owner decision) sets two 448 px columns from 1280 px, as Weight, Level and Timeline have.
- **Fix:** The block of Weight on Home: xl:mx-auto xl:w-230 and a two-column grid. Estimated level, Weight and Today stand in one wrapper that takes column 2 and spans the rows of column 1; the last of those rows is 1fr, so the taller column opens no gap in the other. The source order stays that of home.md, so a phone and a screen reader get Next dose, Suggested site, the wrapper, Latest entries. One column below 1280 px. The welcome form keeps the left column.
- **Code:** ui/src/routes/(app)/+page.svelte:17
- **Resolution:** Built as written.
- **Screens:** [Home](screens/home/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Home, several medications, a dose due and a question](screens/home-busy/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Home, no medication yet](screens/home-no-medication/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Home, a medication without a schedule](screens/home-no-schedule/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Home, what the first screen holds](screens/home-first-view/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Home after logging a dose, with the toast](screens/dose-logged-toast/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Toast: Dose skipped](screens/dose-toast-skipped/README.md) (desktop-1280-light), [Toast: Answer saved](screens/dose-toast-answer/README.md) (desktop-1280-light)

### GB-11

**The menu is one flat list of up to nineteen entries** · usability · this repository · **fixed**

- **Seen:** A member has 14 pages, someone with both roles 17, each with Change theme and Sign out after them. After the first three they stand in no visible order: Account, then eight record pages, then Notifications and Profile, so the three settings pages are apart. No tenant entry has an icon. The More sheet is 886 px high in 775, with both roles 1,066. In the side navigation at 1280 × 800 a person with both roles does not see Profile whole, Erase a record, Change theme or Sign out.
- **Why it matters:** Everything but Home, Timeline and Insights is reached through this list, on a phone always. It has to be read from the top each time.
- **Fix:** Give each tenant entry its icon in nav.ts (possible today). Order the list by subject: Medications, Sites, Weight, Estimated level, Side effects, Intake; then Recap, Export; then Notifications, Profile. For headings ("Your record", "Reports", "You", "People") the kit's NavEntry needs a group name: propose it to the kit together with KIT-25. Owner question: may the menu follow this order in place of the list in spec 17?
- **Code:** ui/src/lib/nav.ts
- **Same cause as:** KIT-05, KIT-25
- **Resolution:** Built: the new order, with the entries of the record before the account’s (owner, 2026-12-24).
- **Screens:** [More sheet](screens/more-sheet/README.md), [More sheet, a person with both roles](screens/more-sheet-both/README.md), [Side navigation, a person with both roles](screens/side-nav-both/README.md), [Home](screens/home/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Timeline](screens/timeline/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Weight](screens/weight/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### GB-12

**On a phone and a tablet the tables of Insights hide the figures they are for** · layout · this repository · **fixed**

- **Seen:** By dose shows 328 of 716 px: Amount, Dates, Doses, Weeks and the first letters of Weight. Change, Per week and the bars are off screen; By injection site shows 328 of 687 px and hides the side effects. At 768 px 481 of 716 px show and Change is cut. Nothing shows that the tables scroll. Dates breaks into four lines, "24 / Sept / – 22 / Oct".
- **Why it matters:** What changed on which dose is the question Insights answers. On a phone, the main device, the answer looks missing.
- **Fix:** Below 1024 px draw each row as a block: "1.7 mg" and its dates as the heading, then "8 doses in 8.9 weeks", "92.6 kg → 88.2 kg", "−4.4 kg · −0.5 kg per week". By injection site: the name, "2 injections · last 13 Nov", then the side effects. The table stays from 1024 px, where it fits.
- **Code:** ui/src/routes/(app)/insights/+page.svelte:85-150
- **Resolution:** Built, with a block per row below 1024 px and the table from there.
- **Screens:** [Insights](screens/insights/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light), [Insights, since the start](screens/insights-since-start/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light), [Insights, several medications](screens/insights-several/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light)

### GB-13

**Erase does not offer a copy first** · content · this repository · **fixed**

- **Seen:** erase.md sets "Want a copy first? [ Export my data ]" between the text and the username. The page goes from "Ask an administrator to disable it" straight to the username field.
- **Why it matters:** Everything a person recorded goes for good, and this line is the only safeguard the design planned for someone who still needs it.
- **Fix:** Add the line as the page spec words it, the button as an outline link to /export.
- **Code:** ui/src/routes/(app)/profile/erase/+page.svelte (before the form)
- **Resolution:** Built as written.
- **Screens:** [Erase everything I recorded](screens/erase/README.md), [Erase everything I recorded, wrong username](screens/erase-refused/README.md), [Erase everything I recorded, single sign-on did not confirm](screens/erase-sso-failed/README.md)

### GB-51

**There is no error page: 404, 403, 500 and 503 are bare text** · state · kit · **fixed**

- **Seen:** Two lines in the corner of a white or black page, without the app's name, navigation, a title or a way back. The automatic check reports the missing title and landmark.
- **Why it matters:** A mistyped address or a short outage puts the person out of the app. DESIGN 3.4 describes these pages.
- **Fix:** Two pages, because two things fail. (1) One generated +error.svelte at the root, drawing a new ErrorScreen (one centred card outside the shell, as DESIGN 3.4 asks: h1, one sentence, one action). 404 and 403: "Page not found", "It may have moved, or you may not have access to it.", "Go to the home page". 503: "Can't reach the server", "You are still signed in. Try again in a moment.", "Try again". Any other status: "Something went wrong", the kit's message for it, "Try again". Without a connection (navigator.onLine is false, also when SvelteKit reports a status of its own): "No connection", "Try again when you're back online.", "Try again", which loads the data again and not the page. A tenant with offline screens lists them there, as KIT-56 does. (2) With the API down the session check fails before any route is chosen, and it must keep failing there (letting the request through would serve pages without a check). SvelteKit answers that with the static error.html, so the kit generates one: the same card and words that hold for every status it can carry ("This page can't be shown", the message, "Try again"), in the device's own system colours, because the app's stylesheet and theme do not reach that file. Both files are the tenant's own, written once like app.html: an upgrade refuses to write a kit file where a tenant has its own, and one tenant has both already. A tenant with its own pages keeps them; the others get these. ErrorScreen stays in the package. In glpbuddy: that a failed save or a sheet reaches this page at all is GB-02 and GB-04.
- **Code:** go/scaffold/templates/ui/tenant/ui/src/routes (no +error.svelte), go/scaffold/templates/ui/tenant/ui/src (no error.html), go/scaffold/repo.go (tenantFilesSince)
- **Same cause as:** KIT-03
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Unknown page, signed in](screens/not-found/README.md), [An entry that does not exist](screens/entry-not-found/README.md), [A medication that does not exist](screens/medication-err-not-found/README.md), [A member opens the users page](screens/no-access-admin/README.md), [The API cannot be reached](screens/api-down/README.md), [Home, loaded while the API is down](screens/load-err-home/README.md), [Timeline, opened from the menu while the API is down](screens/nav-err-timeline/README.md), [Export, the PDF asked for while the API is down](screens/export-err-server/README.md), [Your own names, added while the API is down](screens/names-err-server/README.md), [Injection sites, saved while the API is down](screens/sites-err-server/README.md), [Injection sites, saved with no connection](screens/sites-err-offline/README.md), [Intake, a quick add of water while the API is down](screens/intake-err-server/README.md), [Notifications, a device removed while the API is down](screens/notifications-err-server/README.md), [Profile, saved while the API is down](screens/profile-err-server/README.md), [Profile, saved with no connection](screens/profile-err-offline/README.md), [Add weight, opened while the API is down](screens/sheet-err-open/README.md), [Add weight, opened with no connection](screens/sheet-err-offline/README.md)

### GB-52

**In the light theme the current page is not marked in the side navigation** · usability · kit · **fixed**

- **Seen:** On Timeline, Weight or Profile all entries look the same in light; dark has a fill. With 13 equal words nothing says where one is.
- **Why it matters:** With this many pages the mark matters more here than in the other tenants.
- **Fix:** Use the selected look the kit already has for a radio row and a pressed chip: --accent fill and a 1 px --primary border, in the side navigation and in More. The border, not the fill, carries it (--accent on --card is 1.09:1); hover stays the fill alone. Changes COMPONENTS 10.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:101
- **Same cause as:** KIT-04
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Home](screens/home/README.md) (tablet-768-light, desktop-1280-light, desktop-1920-light), [Timeline](screens/timeline/README.md) (tablet-768-light, desktop-1280-light, desktop-1920-light), [Weight](screens/weight/README.md) (tablet-768-light, desktop-1280-light, desktop-1920-light), [Insights](screens/insights/README.md) (tablet-768-light, desktop-1280-light, desktop-1920-light), [Profile](screens/profile/README.md) (tablet-768-light, desktop-1280-light, desktop-1920-light), [Users](screens/admin-users/README.md) (tablet-768-light, desktop-1280-light, desktop-1920-light)

### GB-53

**Navigation entries without an icon leave a hole** · visual · kit · **fixed**

- **Seen:** Only Change theme, Sign out and More have an icon. All other words are indented by the space of a missing one, in the side navigation, the More sheet and above the tab labels.
- **Why it matters:** It looks unfinished on every page.
- **Fix:** The package exports the icons of the kit's own entries and of Home (navIcons), the generated layout passes them, and an entry without an icon gets a small dot, so the column never has a hole. The layout cannot import an icon library itself: ui/package.json is the tenant's and need not have one. nav.ts is typed NavEntry[], so a tenant can give an icon and mark an entry primary, which its type forbids today; a tenant with entries of its own adds @lucide/svelte at the kit's version, as one already does. In glpbuddy: the 13 entries of nav.ts can have their icons today (GB-11).
- **Code:** go/scaffold/templates/ui/kit/ui/src/routes/(app)/+layout.svelte.tmpl
- **Same cause as:** KIT-05
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [More sheet](screens/more-sheet/README.md), [More sheet, a person with both roles](screens/more-sheet-both/README.md), [More sheet, an administrator without a record](screens/more-sheet-admin/README.md), [Home](screens/home/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Timeline](screens/timeline/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### GB-54

**Kit pages and form pages do not use the design's page widths** · layout · kit · **fixed**

- **Seen:** Account and Users run from 241 px to the right edge at 1280 and 1920 px. The page form of Log dose, Schedule and Add medication stretches each field to 920 px.
- **Why it matters:** A 920 px field for "1.7" hides how short the answer is, and the pages do not match the app's own.
- **Fix:** A Page component with the block built in: one column to 1279 px (720, or 448 for a form), then 448 + 24 + 448 centred, with Page.Main and Page.Aside; the title row spans both, and so does any other child of Page: controls, an alert, a table. FormFrame keeps its 920 px block and offers the same two columns: a form without optional fields uses the left one only, one with its own grid keeps it. Column map: Users, Roles and Access tokens left, their note right; Account: roles and password left, single sign-on and the tenant's sections right; Add user: username and passwords left, Roles right, buttons last on the left. A right column with little in it is accepted by 2.1. A tenant's section may name its column (`column: 'main'` in account-sections; right without it), because an approved design can have it on the left. In glpbuddy: Log dose, Schedule and Add medication split their own fields into the two groups of DESIGN 2.1, what is needed on the left, the optional fields and the note on the right, in that source order.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:153; ui/packages/tenant-kit-ui/src/lib/patterns/FormFrame.svelte
- **Same cause as:** KIT-06
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Account](screens/account/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Users](screens/admin-users/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Roles](screens/admin-roles/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Schedule, as a page (no-JS route)](screens/schedule-page/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Add medication, as a page (no-JS route)](screens/medication-add-page/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### GB-55

**The submit label of Change single sign-on overflows its button** · visual · kit · **fixed**

- **Seen:** In the sheet on a phone the label fills the button from edge to edge.
- **Why it matters:** It looks broken next to Cancel.
- **Fix:** One FormActions component for the footer of every form, in place of the copied grid class, and the same row inside AlertDialog.Footer: a wrapping row; each button flex 1 1 9.375rem, min-width fit-content, white-space normal. Tried in Chromium: two short labels stay side by side from 326 px up, a long one puts the buttons on two lines, and at 200 % text a label that is wider than the sheet wraps inside its button.
- **Code:** go/scaffold/templates/ui-sso/kit/ui/src/routes/(app)/admin/users/[id]/relink/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/components/alert-dialog/alert-dialog-footer.svelte
- **Same cause as:** KIT-07
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Change single sign-on sheet](screens/admin-users-relink/README.md) (phone-360-light, phone-390-light, phone-390-dark)

### GB-70

**Nothing beside Log dose says when the last dose was** · content · this repository · **fixed**

- **Seen:** Right after a dose is logged for a medication without a schedule, Home shows "Ozempic · No schedule" and the same filled Log dose as before. The entry is only in Latest entries, the last card of the page, below the first screen on a phone. The form does not name a last dose either.
- **Why it matters:** Someone who comes back unsure whether the dose is in logs it again, and the record has it twice, with everything GB-01 names. With a schedule the next due date answers the question; without one nothing does.
- **Fix:** One line under the medication on Home and at the top of the form: "Last dose today 09:54 · 0.25 mg", then yesterday, then the date. Time and amount come from listDoses, which the form already reads for the amount it fills in (doseFormData): the newest dose of each medication. Not from Medication, which has no amount, and not from NextDose, whose amount is the planned one. The contract does not change. The line does not say whether another dose is due, and in the form it follows the medication chosen. Owner question: may Home and Log dose show the line "Last dose today 09:54 · 0.25 mg"?
- **Code:** ui/src/routes/(app)/+page.server.ts; ui/src/routes/(app)/+page.svelte (Next dose); ui/src/lib/components/DoseForm.svelte; ui/src/lib/server/doses.ts (doseFormData)
- **Resolution:** Built as written (owner, 2026-12-24). The line comes from the newest 200 doses.
- **Screens:** [Home after logging a dose, with the toast](screens/dose-logged-toast/README.md), [Home, a medication without a schedule](screens/home-no-schedule/README.md), [Log dose sheet](screens/dose-log/README.md), [Log dose sheet, several medications](screens/dose-log-several/README.md)

### GB-71

**A failed save on a long form is told out of sight** · state · kit · **fixed**

- **Seen:** Log dose with the service down: after Save nothing changes on the screen. The message stands above the first field, 649 px above the screen on a phone, and the focus stays on Save. The form is 1,722 px high in a sheet of 775 px, in landscape 1,710 in 358, and it is out of sight at 768 and 1280 px too.
- **Why it matters:** It looks like a tap that did nothing, on the main job of the app. The person taps again or leaves, believing that the dose is in.
- **Fix:** The alert sticks to the top of what scrolls: in the sheet at a negative `top` as large as the sheet's own padding, or the form shows in a gap of 10 px above it; in FormFrame as a page (KIT-38) at 0. Its background is opaque. Save stays under the finger as the retry: FormSheet and FormFrame measure the pressed button before and after the alert appears and scroll by the difference, with the browser's own scroll anchoring off for that moment (Safari has none, Chrome would correct twice). Focus does not move. While the alert stands, the scroller gets a scroll-padding of its height, so that a focused field is never under it. It goes at the next `submit` event of the form, which FormSheet listens to itself. PATTERNS P1 says so. A refusal is not touched: there the focus goes to the first refused field, or to the summary when no field was refused (KIT-50).
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/FormSheet.svelte, FormFrame.svelte; ui/design-system/PATTERNS.md P1
- **Same cause as:** KIT-64
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Log dose sheet from Home, saved while the API is down, seen from Save](screens/dose-err-server/README.md) (phone-390-light, phone-390-dark, landscape-844-light, tablet-768-light, desktop-1280-light)

## Minor

### GB-14

**Pages start at two different left edges on a desktop** · consistency · this repository · **fixed**

- **Seen:** At 1280 px Home, Medications, Intake, Injection sites, Notifications, Profile and Erase start at 241 px; Timeline, Weight, Estimated level, Insights, Side effects, Recap and Export at 293 px. At 1920 px the step is 372 px. Inside a page the widths differ too: on Export the fields end at 720 px in a card of 920, on Side effects the entries are 720 px wide and the button above them ends at 920.
- **Why it matters:** The title jumps sideways with almost every click in the navigation, and the app looks like two.
- **Fix:** One block for every page: 920 px centred from 1280 px (DESIGN 2.1). Lists and forms take its left column or 720 px of it.
- **Code:** max-w-180 without xl:mx-auto xl:w-230 in ui/src/routes/(app)/+page.svelte, medications, intake, sites, notifications, profile, side-effects/names, manage/erase; max-w-180 inside ui/src/routes/(app)/export and side-effects
- **Resolution:** Built as written.
- **Screens:** [Home](screens/home/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Medications](screens/medications/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Intake](screens/intake/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Injection sites](screens/sites/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Notifications, off on this device](screens/notifications-off/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Profile](screens/profile/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Erase everything I recorded](screens/erase/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Your own names](screens/side-effect-names/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Erase a record](screens/manage-erase/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Export](screens/export/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Side effects](screens/side-effects/README.md) (desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### GB-15

**Menu names and page titles differ** · consistency · this repository · **fixed**

- **Seen:** "Level" opens "Estimated level", "Sites" opens "Injection sites", "Recap" opens "Your recap". Spec 17 lists the first entry as "Estimated level".
- **Why it matters:** The level is always called an estimate, and the menu is the one place where it is not. DESIGN 9.2: a thing keeps one name.
- **Fix:** The titles are fixed by the page specs, so the entries follow them: Estimated level, Injection sites, Your recap. The end-to-end tests that use the names change with them. Owner question: may the menu say "Injection sites" and "Your recap", where spec 17 has "Sites" and no recap?
- **Code:** ui/src/lib/nav.ts
- **Resolution:** Built: "Injection sites", "Your recap" and "Estimated level" in the menu, as the pages are called (owner, 2026-12-24).
- **Screens:** [More sheet](screens/more-sheet/README.md), [More sheet, a person with both roles](screens/more-sheet-both/README.md), [Side navigation, a person with both roles](screens/side-nav-both/README.md), [Estimated level](screens/level/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Injection sites](screens/sites/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light), [Recap](screens/recap/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### GB-16

**Filters need a second press, on a button with the name of the filter** · usability · this repository · **fixed**

- **Seen:** On Timeline the group is called Show and so is the button under it; in a custom range there are two Show buttons. Level has a tick box with its own Show button, Weight and Insights a list with one. On a phone the first entry of Timeline starts at 406 px of 844.
- **Why it matters:** A tick that changes nothing looks broken. The controls take the place of the entries on the page people open to look something up.
- **Fix:** Draw the four kinds as chips in one row that wraps: a label around a visible checkbox in the GET form, which is what the kit's ToggleGroup prescribes for a page that works without JavaScript; ToggleGroup itself sends nothing there. Once JavaScript runs, a tick or a choice submits the form at once (goto with the new address, keepFocus and noScroll) and the button is left out. Without JavaScript the button stays. The button of the custom range is called "Show these dates", because its dates are typed in two steps.
- **Code:** ui/src/routes/(app)/timeline/+page.svelte:43-80; ui/src/routes/(app)/level/+page.svelte; ui/src/routes/(app)/weight/+page.svelte; ui/src/routes/(app)/insights/+page.svelte:58-80
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Timeline](screens/timeline/README.md), [Timeline, what the first screen holds](screens/timeline-first-view/README.md), [Timeline, custom range](screens/timeline-custom/README.md), [Timeline, nothing logged yet](screens/timeline-empty/README.md), [Estimated level](screens/level/README.md), [Estimated level, three months with side effects](screens/level-side-effects/README.md), [Weight, in maintenance, stones and pounds](screens/weight-maintenance/README.md), [Insights, several medications](screens/insights-several/README.md)

### GB-17

**The range control breaks into two and three lines on a phone** · layout · this repository · **fixed**

- **Seen:** On Weight five ranges share 358 px, 67 px each: "Since the start" takes three lines and "1 month" two, so the control is 68 px high. Level and Insights wrap in the same way, and "Since the start" on Weight takes two lines at every other width. At 320 px the control is 100 px high.
- **Why it matters:** It is the first thing under the title on three pages, and the words have to be put together from pieces.
- **Fix:** "All" in place of "Since the start", as on Level and Side effects, and segments as wide as their words: flex 1 1 auto, min-width 44 px, 4 px at each side, no wrap inside a segment; the gap stays 4 px. Tried in the browser: Weight stands on one line from 355 px up, Level from 365 px, Insights at every width from 320 px. Below that "All" goes to a second line as a whole segment, on Level also at 360 px. COMPONENTS 7 gives the segments equal widths (flex: 1); with those the words wrap. Owner question: may "Since the start" become "All" on Weight and Insights, and may the segments be as wide as their words, against COMPONENTS 7?
- **Code:** ui/src/routes/(app)/weight/+page.svelte; ui/src/routes/(app)/level/+page.svelte; ui/src/routes/(app)/insights/+page.svelte:20-32
- **Resolution:** Built: "All", and segments as wide as their words (owner, 2026-12-24).
- **Screens:** [Weight](screens/weight/README.md), [Weight, six months](screens/weight-six-months/README.md), [Weight, chart data open](screens/weight-data/README.md), [Weight, in maintenance, stones and pounds](screens/weight-maintenance/README.md), [Weight, the goal is reached: the maintenance offer](screens/weight-offer/README.md), [Estimated level](screens/level/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Estimated level, three months with side effects](screens/level-side-effects/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Estimated level, several medications](screens/level-several/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Insights](screens/insights/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Insights, nothing logged](screens/insights-empty/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Insights, several medications](screens/insights-several/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Weight, one entry in the range](screens/weight-one/README.md)

### GB-18

**Chart labels run into each other and out of the chart** · visual · this repository · **fixed**

- **Seen:** On Weight over six months "0.25 mg" and "0.5 mg" are printed over each other. "Goal 82 kg" is crossed by the weight line. On Level over three months "Planned" is cut to "Plar" at every width. The dose steps differ only by shades of grey that are close to each other.
- **Why it matters:** The labels carry the meaning, because colour alone must not (spec 9.2). A label that cannot be read leaves only the grey.
- **Fix:** Leave out a dose label that would touch the one before it and let the legend carry it, or put it on a second line. Give the goal label a card-coloured backing and place it on the side where the line is not. End-align "Planned" when less than its width is left.
- **Code:** ui/src/lib/components/WeightChart.svelte:52-57,95-135; ui/src/lib/components/LevelChart.svelte
- **Resolution:** Built the other way that the fix names: every dose change keeps its label (spec 9.2), and one that would touch another goes a line down. The chart grows by those lines.
- **Screens:** [Weight, six months](screens/weight-six-months/README.md), [Weight, the goal is reached: the maintenance offer](screens/weight-offer/README.md), [Estimated level, three months with side effects](screens/level-side-effects/README.md)

### GB-19

**Small tables wrap or cut their last column on a phone** · layout · this repository · **fixed**

- **Seen:** Chart data on Weight shows 328 of 394 px and cuts "1.7 mg"; "89.2 kg" wraps, so rows change height. Last 7 days on Intake writes "580 of 2200 ml" in four lines, 97 px a row, and scrolls sideways at 360 px.
- **Why it matters:** These tables are the charts' numbers as text, which the product promises on the same page.
- **Fix:** Put the unit and the target in the column heading ("Weight, kg", "Water, of 2200 ml"), dates without the year when it is this year, and cells that do not wrap. All four columns then fit 328 px.
- **Code:** ui/src/routes/(app)/weight/+page.svelte (Chart data); ui/src/routes/(app)/intake/+page.svelte (Last 7 days); ui/src/routes/(app)/level/+page.svelte (Chart data)
- **Resolution:** Built, with the unit in the headings. Stones and pounds stand in the cells. The table of the level chart still scrolls sideways on a phone.
- **Screens:** [Weight, chart data open](screens/weight-data/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Intake](screens/intake/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Estimated level, how it is worked out and the chart data](screens/level-worked-out/README.md) (phone-360-light, phone-390-light, phone-390-dark)

### GB-20

**The bars of Insights have no heading, and an open period ends in "…"** · content · this repository · **fixed**

- **Seen:** The last column of By dose and By injection site is a black bar with no visible heading. In By dose it stands beside "Per week" and draws the length of the period; for the sites it draws the injections, and all six bars are the same length. The current dose has the dates "23 Oct – …".
- **Why it matters:** Beside "Per week" the bar reads as the loss per week, so the dose taken for longest looks like the one that did most. The page says in words that it does not show this.
- **Fix:** Leave the bars out: the number each one draws stands in the same row. Write "23 Oct to today". insights.md draws both the other way. Owner question: may the bars leave Insights, and may an open period end in "to today"?
- **Code:** ui/src/routes/(app)/insights/+page.svelte:101,116,138,148; ui/src/lib/server/insights.ts:55,67
- **Resolution:** Built: the bars are gone, and an open period ends "to today" (owner, 2026-12-24).
- **Screens:** [Insights](screens/insights/README.md), [Insights, since the start](screens/insights-since-start/README.md), [Insights, several medications](screens/insights-several/README.md)

### GB-21

**Every row carries the full date with the year** · content · this repository · **fixed**

- **Seen:** Latest entries on Home reads "23 Dec 2026 09:25" five times, for today. Weight and Side effects do the same for every entry, and because the dates differ in length the values do not line up. Beside a long medication the date breaks into three lines, "22 Dec / 2026 / 19:00" (home-busy).
- **Why it matters:** The part that differs is at the end of the longest text in the row. On Home the question is whether today's dose is in.
- **Fix:** Today and Yesterday as words with the time, "18 Dec 17:07" within this year, the year only for older entries. A fixed width with tabular figures for the date, so that values start on one line. The date does not wrap and does not shrink.
- **Code:** ui/src/routes/(app)/+page.svelte (Latest entries); ui/src/routes/(app)/weight/+page.svelte; ui/src/routes/(app)/side-effects/+page.svelte
- **Resolution:** Built as written.
- **Screens:** [Home](screens/home/README.md), [Weight](screens/weight/README.md), [Weight, in maintenance, stones and pounds](screens/weight-maintenance/README.md), [Side effects](screens/side-effects/README.md), [Side effects, all](screens/side-effects-all/README.md), [Home, several medications, a dose due and a question](screens/home-busy/README.md) (phone-360-light, phone-390-light, phone-390-dark)

### GB-22

**Rows that open an entry do not look as if they did** · usability · this repository · **fixed**

- **Seen:** Entries on Timeline, Home, Weight, Side effects and Intake are plain lines of text. They are links to the edit form, but only an underline on hover says so. weight.md and side-effects.md draw a "›" at the end of each row.
- **Why it matters:** This is the only way to correct or delete an entry, and a phone has no hover. Someone who recorded a wrong dose finds no Edit anywhere.
- **Fix:** A muted chevron at the end of each row, one shared row component for the five lists, and the hover fill of --accent in place of the underline.
- **Code:** ui/src/routes/(app)/timeline/+page.svelte:92-140; ui/src/routes/(app)/weight/+page.svelte; ui/src/routes/(app)/side-effects/+page.svelte; ui/src/routes/(app)/intake/+page.svelte; ui/src/routes/(app)/+page.svelte
- **Resolution:** Built. At 200 % text the time stands above what was logged.
- **Screens:** [Timeline](screens/timeline/README.md), [Home](screens/home/README.md), [Weight](screens/weight/README.md), [Side effects](screens/side-effects/README.md), [Intake](screens/intake/README.md)

### GB-23

**A late dose is called "Next dose" with a date in the past** · content · this repository · **fixed**

- **Seen:** On 23 December Medications says "Next dose 22 Dec 2026" for Zepbound. Home says "Due since Tuesday 08:00" for the same dose.
- **Why it matters:** Two pages answer the same question differently, and here the late dose looks planned.
- **Fix:** Use the words of Home on Medications: "Due since Tuesday 08:00", with the date when it is a week ago or more (GB-29). Owner question: may Medications say "Due since …" for a late dose?
- **Code:** ui/src/routes/(app)/medications/+page.svelte; ui/src/lib/server/schedules.ts:29-32
- **Resolution:** Built: Medications says "Due since …" for a late dose, as Home does (owner, 2026-12-24).
- **Screens:** [Medications, several and an archived one](screens/medications-several/README.md)

### GB-24

**"No medications yet." stands above a list of archived ones** · content · this repository · **fixed**

- **Seen:** After the only medication is archived the page says "No medications yet." and, right below, "Archived: Mounjaro · 2 doses".
- **Why it matters:** "Yet" is untrue for someone who has taken one for months.
- **Fix:** With an archive the card says "No active medications."
- **Code:** ui/src/routes/(app)/medications/+page.svelte (empty card)
- **Resolution:** Built as written.
- **Screens:** [Toast: Medication archived](screens/medication-toast-archived/README.md)

### GB-25

**Edit opens a sheet with nothing to edit** · usability · this repository · **fixed**

- **Seen:** For a medication from the catalogue Edit opens "Edit medication" with its name, a fold "Archive this medication" and Cancel. No field and no Save.
- **Why it matters:** Someone who wants to change the strength looks here first, and nothing says that it is done in Schedule.
- **Fix:** The button and the sheet are named by what they offer: Archive for a medication with doses, Delete for one without, which medications.md allows to be deleted instead. The sheet starts with "Change the amount in its schedule." and a link to it. A medication of one's own keeps Edit. The colour that medications.md lists here is not built. Owner question: may a medication from the catalogue show Archive or Delete in place of Edit, and may its colour leave medications.md, now that the palette is neutral?
- **Code:** ui/src/routes/(app)/medications/[medication]/+page.svelte:33; ui/src/routes/(app)/medications/+page.svelte
- **Resolution:** Built: a medication from the catalogue shows Archive, or Delete while it has no dose, and its sheet says that the amount is changed in the schedule (owner, 2026-12-24).
- **Screens:** [Edit medication sheet, from the catalogue](screens/medication-edit/README.md)

### GB-26

**Units and limits stand under the fields instead of beside them** · layout · this repository · **fixed**

- **Seen:** Log dose: "Amount", the field, then "In mg" below. Schedule: "Every", 7, "Days". Export: "(at most 366 days)" in brackets under From. The page specs draw "[ 0.5 ] mg" and "[ 7 ] days".
- **Why it matters:** "Every 7" and "Amount 1.7" are half a sentence until the eye finds the small grey line. For a dose the unit is half of the number.
- **Fix:** Put the unit in the label, as Weight does: "Amount (mg)", "Every (days)", and in the plan "Step 1 (mg)". Export: "A range of at most 366 days." The accessible names change, so the tests do too. Without an answer the labels stay and the unit stands beside its field, as dose.md and schedule.md draw it. Owner question: may the labels carry the unit: "Amount (mg)", "Every (days)", "Step 1 (mg)"?
- **Code:** ui/src/lib/components/DoseForm.svelte:75; ui/src/routes/(app)/medications/[medication]/schedule/+page.svelte; ui/src/routes/(app)/export/+page.svelte
- **Resolution:** Built as written (owner, 2026-12-24). The two labels of the medication form that have a sentence of their own, "Half-life, in hours" and "Time to peak, in hours", stay.
- **Screens:** [Log dose sheet](screens/dose-log/README.md), [Edit dose sheet](screens/dose-edit/README.md), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md), [Schedule sheet](screens/schedule-edit/README.md), [Schedule sheet, a new schedule](screens/schedule-new/README.md), [Schedule, as a page (no-JS route)](screens/schedule-page/README.md), [Export](screens/export/README.md)

### GB-27

**Log dose does not say of what** · content · this repository · **fixed**

- **Seen:** With one medication its field is hidden, as dose.md asks, and the form shows "Log dose, Amount 1.7, In mg". The name appears nowhere in the sheet or on the page.
- **Why it matters:** The form records a drug and an amount, and shows only the amount. After a change of medication there is nothing to check it against.
- **Fix:** One line under the title: "Wegovy · injection", the look Edit medication already has.
- **Code:** ui/src/lib/components/DoseForm.svelte:58-60
- **Resolution:** Built as written.
- **Screens:** [Log dose sheet](screens/dose-log/README.md), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md), [Edit dose sheet](screens/dose-edit/README.md), [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md), [Log dose from Timeline, refused in the sheet](screens/dose-log-refused-sheet/README.md)

### GB-28

**Past the goal, the distance still reads as if the goal were ahead** · content · this repository · **fixed**

- **Seen:** With a goal of 82 kg and a last weight of 81.6 kg, Weight says "0.4 kg to your goal of 82 kg", with the offer of maintenance (weight-offer) and with a single entry in the range (weight-one). The service sends the distance without its direction.
- **Why it matters:** The sentence is wrong for everyone who has reached the goal, on the page that offers maintenance for that very reason.
- **Fix:** "0.4 kg below your goal of 82 kg", or "above" for a goal of gaining, in the plain words the band uses ("Below the band by …"). No praise. Owner question: may Weight say "0.4 kg below your goal of 82 kg" once the goal is passed?
- **Code:** ui/src/routes/(app)/weight/+page.server.ts:133; api/internal/service/weights.go:274
- **Resolution:** Built: "0.4 kg below your goal of 82 kg" once the goal is passed (owner, 2026-12-24).
- **Screens:** [Weight, the goal is reached: the maintenance offer](screens/weight-offer/README.md), [Weight, one entry in the range](screens/weight-one/README.md)

### GB-29

**A due day a week away or a week late is only a weekday** · content · this repository · **fixed**

- **Seen:** After a skip on Wednesday 23 December, Home says "Due Saturday 08:00 · in 9 days 21 hours". This Saturday is the 26th; the dose is due on 2 January. A late dose has no such second half: "Due since Tuesday 08:00" reads the same one day and eight days late (home-busy shows it one day late; read in dueLine).
- **Why it matters:** Read quickly, it is this Saturday, and that is a dose taken a week early. For a late dose the person cannot tell whether one or two were missed.
- **Fix:** From seven days on, ahead or behind, add the date: "Due Saturday 2 January 08:00 · in 9 days 21 hours", "Due since Tuesday 15 December 08:00". Owner question: may the date be added to a due day that is a week or more away?
- **Code:** ui/src/lib/server/schedules.ts:29-32
- **Resolution:** Built: from seven days on, ahead or behind, a due day has its date (owner, 2026-12-24).
- **Screens:** [Toast: Dose skipped](screens/dose-toast-skipped/README.md), [Home, several medications, a dose due and a question](screens/home-busy/README.md)

### GB-30

**Profile explains the time zone and the units after the daily targets** · content · this repository · **fixed**

- **Seen:** "Future doses keep their clock time in the new time zone." and "Your entries are kept exactly as you typed them and shown in the new unit." stand under Water (ml). On a phone the first is 1,420 px below the time zone, the second 800 px below the units. Under the time zone Profile says "You can change it later in Profile."
- **Why it matters:** Someone who changes the time zone decides without the one sentence that matters. profile.md puts each beside its change.
- **Fix:** Move each sentence under its field, and drop "You can change it later in Profile." on Profile itself; Welcome keeps it.
- **Code:** ui/src/routes/(app)/profile/+page.svelte; ui/src/lib/components/ProfileFields.svelte
- **Resolution:** Built as written.
- **Screens:** [Profile](screens/profile/README.md), [Profile, maintenance on, other units](screens/profile-maintenance/README.md), [Profile, right after Save](screens/profile-saved/README.md)

### GB-31

**Three choices of unit take seven rows** · layout · this repository · **fixed**

- **Seen:** kg, lb, st and lb, cm, ft and in, ml, US fl oz: seven 60 px rows under the grey captions Weight, Height and Water, 565 px in all, on Welcome and on Profile.
- **Why it matters:** Half of the first form a new person sees is about units with sensible defaults, and Start is below the fold.
- **Fix:** Lay the options of each group side by side (three columns for weight, two for the others; the rows stay 48 px or more). The captions stay as they are.
- **Code:** ui/src/lib/components/ProfileFields.svelte
- **Resolution:** Built as written.
- **Screens:** [Home, first sign-in: the welcome form](screens/home-welcome/README.md), [Home, welcome form refused](screens/home-welcome-refused/README.md), [Profile](screens/profile/README.md), [Profile, refused](screens/profile-refused/README.md)

### GB-32

**Before the profile exists, every menu entry leads back to Welcome** · usability · this repository · **fixed**

- **Seen:** On first sign-in the navigation shows all 13 pages of the app. The twelve besides Home send the person back to the same form without a word (read in the code: a page without a profile redirects to Home).
- **Why it matters:** Twelve links that seem broken are the first thing a new person can try.
- **Fix:** Until the profile exists the navigation holds Home, Account, Change theme and Sign out. The app's Layout slot can do it without the kit: page from $app/state carries Home's load, which says mode "welcome". What Home said last is kept in the state of the component, because Account's data has no mode; never in a module, which on the server is shared by everyone. After a reload of Account the slot knows nothing and shows the full list, as today. Home stays in the list: from Account it is the only way back to Welcome.
- **Code:** ui/src/lib/slots/Layout.svelte (shown); ui/src/routes/(app)/+page.server.ts (mode); ui/src/lib/server/glp.ts:156-175
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Home, first sign-in: the welcome form](screens/home-welcome/README.md), [Home, welcome form refused](screens/home-welcome-refused/README.md)

### GB-33

**After erasing everything, nothing says that it worked** · state · this repository · **fixed**

- **Seen:** The person lands on the plain sign-in page. erase.md lists the state "Everything you recorded was erased."
- **Why it matters:** After the one step that cannot be undone, being signed out looks like an error as much as a success.
- **Fix:** A public page of the app, /erased, outside the signed-in layout: it says what happened and has one button, Sign in, and nothing about the person. The path goes into ui.public_paths in tenantkit.yaml, and tenantkit upgrade writes it into hooks.server.ts. Both ways to erase redirect there in place of /login: the one with the username and the one that comes back from single sign-on. Owner question: may the page say "Everything you recorded was erased. Your account is still there; signing in again starts an empty record."?
- **Code:** ui/src/routes/(app)/profile/erase/+page.server.ts:33; ui/src/routes/(app)/profile/erase/confirm/+page.server.ts:22; tenantkit.yaml (ui)
- **Resolution:** Built as written (owner, 2026-12-24): both ways to erase end on /erased.
- **Screens:** [After Erase everything I recorded: the sign-in page](screens/erase-done/README.md)

### GB-34

**Refusals are drawn in four ways** · consistency · this repository · **fixed**

- **Seen:** A red box with a title and a list (forms in sheets); a thin grey box like a note (Injection sites, Notifications, Skip); a black-edged box (Export); bare red text (Insights). On Injection sites "Keep at least one site" has the same look as "Saved".
- **Why it matters:** The grey box does not read as a refusal, and a person has to learn four signs for one thing.
- **Fix:** One look, the destructive variant of the kit's Alert, for each refusal that belongs to no field; the summary only where fields have messages. The red box becomes that look with KIT-10 (GB-79).
- **Code:** ui/src/routes/(app)/sites/+page.svelte:50; ui/src/routes/(app)/notifications/+page.svelte:79; ui/src/routes/(app)/medications/+page.svelte:71; ui/src/routes/(app)/insights/+page.svelte:53; the skip page
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Injection sites, all switched off, refused](screens/sites-refused/README.md), [Notifications, an eleventh device, refused by the server](screens/notifications-err-limit/README.md), [Notifications, the browser cannot subscribe](screens/notifications-err-subscribe/README.md), [Skip sheet, the dose is no longer due](screens/skip-err-gone/README.md), [Medications, restoring a ninth one, refused](screens/medication-err-restore/README.md), [Add medication, a ninth one, refused by the server](screens/medication-err-limit/README.md), [Insights, custom range refused](screens/insights-refused/README.md), [Export, nothing ticked, refused](screens/export-refused/README.md)

### GB-35

**A dose that was settled elsewhere keeps a form that cannot work** · state · this repository · **fixed**

- **Seen:** "This question has lapsed, so your usual day stays." stands under "Check the fields with a message.", with both answers and Continue still there. "This dose is no longer due, so it can't be skipped." leaves Skip this dose active. Home behind still shows the old state.
- **Why it matters:** The sentence says it is over and the buttons say it is not. Pressing again gives the same refusal.
- **Fix:** Show only the sentence and Close, and refresh the page behind when the sheet closes.
- **Code:** ui/src/routes/(app)/doses/[dose]/question/+page.svelte; ui/src/routes/(app)/medications/[medication]/schedule/occurrences/[occurrence]/skip/+page.server.ts:40
- **Resolution:** Built: the sentence and Close are all that is left. Without JavaScript the page is still a 404.
- **Screens:** [Question sheet, answered elsewhere in the meantime](screens/question-err-lapsed/README.md), [Skip sheet, the dose is no longer due](screens/skip-err-gone/README.md)

### GB-36

**Water and names offer no Undo, and Restore does not say that the schedule stays paused** · usability · this repository · **fixed**

- **Seen:** Water added and Name removed (one tap, no question) are toasts without an action. Archive also pauses the schedule and Restore does not resume it: the toast says "Medication restored", the row "Paused". The timeline row of a skipped dose is not a link, so a skip cannot be taken back at all, and the sheet does not say so.
- **Why it matters:** DESIGN 4.5 asks for Undo on reversible edits. +500 ml tapped for +250 ml now takes three steps to mend. Someone who restores a medication expects its reminders back.
- **Fix:** Undo only where it brings the former state back: water (delete the entry; ?/quick has to return its id) and a removed name, which has no entries (add it again). Archive and Pause get none, because Resume starts from today and an overdue dose would be lost. The toast after Restore says "Medication restored. Its schedule is paused." and has a link Schedule, which opens its sheet. The sheet of Skip says "You cannot take this back.", until the contract has a method for it. Owner question: may Restore and Skip say these two sentences, and is a method that takes back a skip wanted later?
- **Code:** ui/src/routes/(app)/intake/+page.svelte (quickAdd); ui/src/routes/(app)/intake/+page.server.ts (quick); ui/src/routes/(app)/side-effects/names/+page.svelte; ui/src/routes/(app)/medications/+page.svelte:82; api/internal/store/medications.go:221-262
- **Resolution:** Built: Undo after water and after a removed name; Restore says that the schedule stays paused and links to it, and Skip says that it is final (owner, 2026-12-24).
- **Screens:** [Intake after a quick add of water](screens/intake-water-toast/README.md), [Toast: Name removed](screens/names-toast-removed/README.md), [Toast: Dose skipped](screens/dose-toast-skipped/README.md), [Skip this dose sheet](screens/dose-skip/README.md), [Toast: Medication restored](screens/medication-toast-restored/README.md)

### GB-37

**Toasts pile up on Intake and Notifications** · state · this repository · **fixed**

- **Seen:** Two taps on +250 ml show two "Water added" toasts, one over the other. On Notifications "Reminders on" stays behind "Device removed". savedInSheet clears the old toast first; these pages do not.
- **Why it matters:** The stack grows with each tap and covers the lower entries for six seconds after the last one.
- **Fix:** toast.dismiss() before the toast in both handlers, best in one helper that all the app's toasts use.
- **Code:** ui/src/routes/(app)/intake/+page.svelte:13 (quickAdd); ui/src/routes/(app)/notifications/+page.svelte (after)
- **Resolution:** Built as written.
- **Screens:** [Intake after a quick add of water](screens/intake-water-toast/README.md), [Toast: Device removed](screens/notifications-toast-removed/README.md), [Toast: Reminders off for this device](screens/notifications-toast-off/README.md)

### GB-38

**After Add, the field still holds the name just added** · state · this repository · **fixed**

- **Seen:** Your own names: "Dry mouth" is in the list, the toast says "Name added", and New name still reads "Dry mouth".
- **Why it matters:** It looks as if it had not been taken; a second tap answers "You already have this name."
- **Fix:** Reset the form after a successful Add and leave the focus in the field.
- **Code:** ui/src/routes/(app)/side-effects/names/+page.svelte (after)
- **Resolution:** Built as written.
- **Screens:** [Toast: Name added](screens/names-toast-added/README.md)

### GB-39

**Remove falls onto a line of its own, indented** · layout · this repository · **fixed**

- **Seen:** On a phone Remove stands under the name on Your own names, and on Notifications under "Safari on iPhone" but beside "Firefox on Linux". Without a border it looks like stray text, 17 px in from the edge.
- **Why it matters:** The row changes shape with the length of a word, and it is not plain what Remove belongs to.
- **Fix:** Remove keeps its word, as DESIGN 4.5 asks for a destructive action, and becomes an outline button in a fixed place. On Notifications each row is a grid of 1fr and auto: the device on the left, Remove at the end of the row at every width. On Your own names the field and Rename share a line and Remove stands under them at the left edge, in every row.
- **Code:** ui/src/routes/(app)/side-effects/names/+page.svelte:30-60; ui/src/routes/(app)/notifications/+page.svelte:108-118
- **Resolution:** Built as written.
- **Screens:** [Your own names](screens/side-effect-names/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Toast: Name added](screens/names-toast-added/README.md) (phone-390-light, phone-390-dark), [Your own names, thirty names, the most allowed](screens/names-err-limit/README.md) (phone-390-light, phone-390-dark), [Your own names, a name used twice](screens/names-err-duplicate/README.md) (phone-390-light, phone-390-dark), [Notifications, off on this device](screens/notifications-off/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Notifications, an eleventh device, refused by the server](screens/notifications-err-limit/README.md) (phone-390-light, phone-390-dark), [Notifications, blocked by the browser](screens/notifications-blocked/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Notifications, just turned on](screens/notifications-on/README.md) (phone-360-light, phone-390-light, phone-390-dark)

### GB-40

**Notifications has two filled buttons and never says what ntfy is** · hierarchy · this repository · **fixed**

- **Seen:** "Turn on reminders on this device" and "Turn on" under the heading "ntfy" are both filled. The section holds the word ntfy, Off and the button; when it is on, a server address and a topic with no explanation.
- **Why it matters:** The second button competes with the one almost everyone wants, and offers something without saying what it does. Whoever knows the topic can read the reminders, and nothing says so.
- **Fix:** Turn on under ntfy becomes outline. One sentence under the heading: "ntfy is a separate app that can show the same reminder. Anyone who has the topic can see it." Owner question: may Notifications say this about ntfy?
- **Code:** ui/src/routes/(app)/notifications/+page.svelte:128-150
- **Resolution:** Built as written (owner, 2026-12-24).
- **Screens:** [Notifications, off on this device](screens/notifications-off/README.md), [Notifications, the browser cannot subscribe](screens/notifications-err-subscribe/README.md), [Notifications, an eleventh device, refused by the server](screens/notifications-err-limit/README.md), [Notifications, ntfy on](screens/notifications-ntfy/README.md), [Notifications, just turned on](screens/notifications-on/README.md)

### GB-41

**Four empty pages stop without a next step or a word** · content · this repository · **fixed**

- **Seen:** Timeline says "Nothing logged yet" under a full set of filters, Recap "Log a dose and a weight to see your recap." without a button, Injection sites "You have no injections" as one bare line. Weight, Side effects, Medications and Level each offer the next step. Your own names shows the field New name and nothing above it.
- **Why it matters:** A new person arrives here by looking around, and the pages lead nowhere.
- **Fix:** Timeline: Log dose, or Add medication when there is none, and no filters until something is logged. Recap: Log dose and Add weight. Injection sites: the dashed card of the others with Add medication. Your own names: "No names of your own yet." above the field.
- **Code:** ui/src/routes/(app)/timeline/+page.svelte:86-90; ui/src/routes/(app)/recap/+page.svelte:33; ui/src/routes/(app)/sites/+page.svelte; ui/src/routes/(app)/side-effects/names/+page.svelte:27
- **Resolution:** Built as written.
- **Screens:** [Timeline, nothing logged yet](screens/timeline-empty/README.md), [Recap, too little to recap](screens/recap-empty/README.md), [Injection sites, no injections](screens/sites-no-injection/README.md), [Your own names, none yet](screens/side-effect-names-empty/README.md)

### GB-42

**The messages at the top of a form do not lead to their fields** · accessibility · this repository · **fixed**

- **Seen:** The summary lists the messages as plain text. For a medication of your own the summary is at the top of a 2,445 px form and the fields with the messages are at its end; in Schedule and Log dose they are a screen apart.
- **Why it matters:** The person reads "Enter a name" and has to find where. A summary is there to take people to the field, by keyboard and screen reader above all.
- **Fix:** Pass the id of each field to FormErrorSummary (its errors take a field, and it then draws a link). It comes with the kit's next release, which moves the focus to the first refused field (KIT-50), makes each link 44 px high (KIT-09) and gives the box its look (KIT-10); before that the summary takes the focus itself.
- **Code:** ui/src/lib/components/DoseForm.svelte:54; ui/src/routes/(app)/medications/new/+page.svelte (summary); the other forms alike
- **Same cause as:** KIT-50, KIT-09
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Add medication sheet, something else, refused](screens/medication-add-custom-refused/README.md), [Schedule sheet, refused](screens/schedule-refused/README.md), [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md), [Log dose from Timeline, refused in the sheet](screens/dose-log-refused-sheet/README.md), [Add weight sheet, refused](screens/weight-add-refused/README.md), [Turn on maintenance sheet, nothing typed](screens/maintenance-err-blank/README.md)

### GB-43

**Level asks for a half-life without saying for which medication** · content · this repository · **fixed**

- **Seen:** "Add a half-life and a time to peak to see an estimate" is an underlined line in a card above the chart. The name of the medication is there for screen readers only.
- **Why it matters:** With several medications the reader has to open the link to learn what it is about.
- **Fix:** Show what the screen reader hears: "Metformin: add a half-life and a time to peak to see an estimate", with an outline button "Edit Metformin". Owner question: may this line, which level.md has without a name, start with the medication?
- **Code:** ui/src/routes/(app)/level/+page.svelte:24-35
- **Resolution:** Built as written (owner, 2026-12-24).
- **Screens:** [Estimated level, several medications](screens/level-several/README.md)

### GB-56

**Sign-in and rate limit do not use the fixed sentences** · content · kit · **fixed**

- **Seen:** A wrong password answers "The username or password is not right"; the design fixes "Incorrect username or password". Too many attempts answers "Too many attempts, try again later"; the design says "try again in a minute".
- **Why it matters:** "Later" leaves the person guessing whether to wait a minute or a day.
- **Fix:** The kit exports them once and the screens, the generated pages and errors.ts use them, telling offline from a server that fails as savedAs does. Where nothing was being saved (Sign in, Revoke, Disable): "No connection. Try again when you're back online." and "Something went wrong on our side. Try again in a moment." Adds these two to DESIGN 8.2. In glpbuddy: exports and sheets that cannot open use the same two sentences (GB-02, GB-04).
- **Code:** ui/packages/tenant-kit-server/src/errors.ts:13; go/scaffold/templates/ui/kit/ui/src/routes/login/+page.server.ts.tmpl:74; ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte:52
- **Same cause as:** KIT-11
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Sign in, wrong password](screens/login-refused/README.md), [Sign in, too many attempts (the answer made in the browser)](screens/login-err-limit/README.md)

### GB-57

**Sign in clears the password when the service was the problem** · state · kit · **fixed**

- **Seen:** With the service down the page says so and empties the password.
- **Why it matters:** The person has to type it again for each try and may think that it was wrong.
- **Fix:** LoginScreen takes keepPassword, which the generated page sets for every status but a wrong password.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/LoginScreen.svelte; go/scaffold/templates/ui/kit/ui/src/routes/login/+page.svelte.tmpl
- **Same cause as:** KIT-49
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Sign in, the API is down](screens/login-err-server/README.md)

### GB-58

**A blank sign-in is refused by the browser's bubble** · consistency · kit · **fixed**

- **Seen:** Sign in with nothing typed shows the browser's own message, in the browser's language and look; the page itself does not change.
- **Why it matters:** DESIGN 8.4: blank fields are refused on the field.
- **Fix:** novalidate on the three forms, each blank field refused under itself ("Enter your username", "Enter your password", "Enter a name").
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/LoginScreen.svelte; ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte; go/scaffold/templates/ui/kit/ui/src/routes/(app)/account/tokens/new/+page.svelte.tmpl
- **Same cause as:** KIT-48
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Sign in, nothing typed](screens/login-err-blank/README.md)

### GB-59

**Add user tells one problem at a time, and the action changes its name** · usability · kit · **fixed**

- **Seen:** An empty form marks only the password; the blank username is not mentioned. The button on Users and the title say Add user, the button in the sheet Create user.
- **Why it matters:** Each try finds the next mistake.
- **Fix:** Check every field before sending, on the client and on the server; show every message and focus the first refused field, as PATTERNS P1 has it. One name each. "Add user" opens "Add user" and submits "Add user". "Create token" opens "Create token" and submits "Create token". "Reset password" submits "Reset password" (SetPasswordForm takes the label). Listed in the release notes as deliberate renames. The default label of SetPasswordForm stays "Set password", which is right under "Set your password"; only the Reset password page passes its own.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl; go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte
- **Same cause as:** KIT-22, KIT-12
- **Resolution:** Fixed by tenant kit v1.7.0. glpbuddy has no page for access tokens, so that part does not apply.
- **Screens:** [Add user sheet, refused](screens/admin-users-add-refused/README.md), [Add user sheet](screens/admin-users-add/README.md)

### GB-60

**A username that is taken is refused at the top of the form** · state · kit · **fixed**

- **Seen:** "That name is already taken" stands in a box above the fields; the username field is not marked.
- **Why it matters:** The message is away from the field that has to change.
- **Fix:** The three pages return the field with the message. "That username is already taken" under Username; the subject message under New subject; "Choose at least one scope" under the boxes of Scopes, in a new Fieldset component (legend, controls, hint and message, aria-describedby on the fieldset). An alert stays for what no field caused. A fieldset cannot take focus, so for Scopes the focus and the link of the summary go to its first checkbox. The package gets a NativeSelect in the same step, with the refused state of Input: COMPONENTS 2 leaves it to its first user, and all four tenants have styled one by hand, one of them without that state (happybabytracker HB-63).
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.server.ts.tmpl:62; tokens/new; relink
- **Same cause as:** KIT-35
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Add user sheet, the username is taken](screens/users-err-duplicate/README.md)

### GB-61

**Change password does not say which password is wrong** · content · kit · **fixed**

- **Seen:** "The current password is wrong, or the new one is not allowed" covers two problems, and the form gives no rule for the new password.
- **Why it matters:** The person has to guess which of the two to change.
- **Fix:** Show the hint and check the length first with passwordProblem, as Reset password does. The refusal left is then the current password: "The current password is wrong", at that field. The hint goes while the field has the message that says the same (KIT-43).
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte; go/scaffold/templates/ui/kit/ui/src/routes/(app)/account/+page.server.ts.tmpl:76
- **Same cause as:** KIT-36
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Account, the current password is wrong](screens/account-err-wrong/README.md)

### GB-62

**The signed-in devices cannot be told apart** · usability · kit · **fixed**

- **Seen:** Account lists each session as "Chrome on Linux, Last used 2026-12-23" with a Sign out button. The date is written as in a file and has no time, so sessions of one day are the same three lines. The number of rows comes from the test bench; the sameness does not. The list is the app's own (SessionsSection.svelte), because the kit has none yet.
- **Why it matters:** Someone who wants to sign out a lost phone cannot find it.
- **Fix:** A `DevicesSection` in the package, taken from happybabytracker, whose page spec fixes its words: the title "Signed-in devices"; "Each row is a device or browser where you’re signed in. Signing one out ends that session only."; a row per session with the device, the Badge "This device" with "Active now", or "Last active 3 hours ago" and Sign out; "Sign out all other devices", which opens a second step that names the number, says that this device stays signed in, and works without JavaScript; "No other devices are signed in."; the toasts "Signed out {device}" and "Signed out of all other devices". One line is added: the API moves last_seen_at only for a sliding session, so when it equals created_at the row says "Signed in 3 hours ago". When the list cannot be read the section says so and the rest of Account stays. A generated file exports it as an account section with its load and its two actions; the starter slots/account.ts lists it. An app adds one line; the two that have a list of their own replace it with that line, and for the others it stays their choice. In glpbuddy: the kit's section replaces lib/components/SessionsSection.svelte, its entry in lib/slots/account.ts and the route /sessions/revoke.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/ (new); go/scaffold/templates/ui/kit/ui/src/lib/devices-section.ts.tmpl (new); ui/tenant/ui/src/lib/slots/account.ts.tmpl; proto/tenantkit/identity/v1/session.proto:39,45
- **Same cause as:** KIT-63
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Account](screens/account/README.md)

### GB-63

**Titles stand at two heights, with a wide gap under them** · layout · kit · **fixed**

- **Seen:** The title starts at 64 px on Home and Insights and at 75 px on Weight and Medications, where a button is beside it. From the title to the first card there are 42 px; the cards are 18 px apart. From 768 px an empty row stands above the title.
- **Why it matters:** The title moves up and down from page to page, and a phone loses a card line on each.
- **Fix:** Draw the header row from 768 px only when it has something in it (a header or actions snippet). Title and action share a row, centred on each other; the description goes under both, over the full width. The action drops below only when the two do not fit on one line (Access tokens at 360 px). The header gives 18 px to what follows, once: screens add no gap of their own. With a rule: 18 px above it and 18 px below.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:158; ui/packages/tenant-kit-ui/src/lib/components/page-header/page-header.svelte; ui/packages/tenant-kit-ui/src/lib/components/page-header/page-header.svelte
- **Same cause as:** KIT-14, KIT-15, KIT-16
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Home](screens/home/README.md), [Weight](screens/weight/README.md), [Medications](screens/medications/README.md), [Insights](screens/insights/README.md), [Timeline](screens/timeline/README.md)

### GB-64

**The title of a sheet and its Close button are not on one line** · visual · kit · **fixed**

- **Seen:** In every sheet the title is centred 20 px lower than the ✕ beside it.
- **Why it matters:** It is the first line of every sheet, and it looks misaligned.
- **Fix:** Close is centred on the 48 px header block: level with a one-line title, and between the lines of a title with a second line.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/sheet/sheet-content.svelte
- **Same cause as:** KIT-13
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Log dose sheet](screens/dose-log/README.md), [Add weight sheet](screens/weight-add/README.md), [More sheet](screens/more-sheet/README.md), [Schedule sheet](screens/schedule-edit/README.md), [Log side effect sheet](screens/side-effect-log/README.md), [Add protein sheet](screens/intake-add/README.md), [Turn on maintenance sheet](screens/maintenance-on/README.md)

### GB-65

**An administrator has a tab bar with one tab and no way back to Home** · layout · this repository · **fixed**

- **Seen:** morgan sees only More in the bar on Home, Users and Erase a record. Home is not in the More sheet either: the app's own Layout slot counts it among the record pages. Spec 5.1 leaves the app's entries out for an account without the member role.
- **Why it matters:** A whole bar for one button, and Users, the only job of the role, is two taps away. The page that explains why there is no record cannot be reached again.
- **Fix:** In the slot Home stays for everyone, and for an administrator without the member role Users is marked primary, so the bar holds Home, Users and More. The kit changes only what a new app starts with (KIT-24). Owner question: may an administrator keep Home in the navigation, against spec 5.1, and have Users as a tab?
- **Code:** ui/src/lib/slots/Layout.svelte (own, shown); ui/src/lib/nav.ts
- **Same cause as:** KIT-24
- **Resolution:** Built: an administrator keeps Home (owner, 2026-12-24). Users as a tab, also decided, comes with the kit’s next version.
- **Screens:** [Home, an account that manages people](screens/home-manager/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Users](screens/admin-users/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Erase a record](screens/manage-erase/README.md) (phone-360-light, phone-390-light, phone-390-dark), [An administrator without a record opens Weight](screens/no-access-record/README.md) (phone-390-light, phone-390-dark), [More sheet, an administrator without a record](screens/more-sheet-admin/README.md)

### GB-66

**Roles draws cards inside a table** · layout · kit · **fixed**

- **Seen:** Each role is a bordered card in a table cell, so the lines double and the names do not line up.
- **Why it matters:** Two frames for one short list.
- **Fix:** One card with a row per role, as on Users (KIT-01): each row is a native disclosure whose summary is the name (15/600) with the count as a muted note, and the permissions are inside.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/RolesScreen.svelte
- **Same cause as:** KIT-19
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Roles](screens/admin-roles/README.md)

### GB-72

**The planned lines of Level do not say which medication** · content · this repository · **fixed**

- **Seen:** With two medications the card Planned reads "29 Dec 2026: about 5.41 mg if you take 5 mg on time", then "27 Dec 2026: about 36.28 units if you take 20 units on time". No name, and the later date first.
- **Why it matters:** Only the unit tells them apart. With two medications in mg nothing does.
- **Fix:** With several medications each line starts with the name, after its number if GB-09 is built, and the lines follow the dates. Owner question: may the lines under Planned start with the medication's name when there are several?
- **Code:** ui/src/lib/server/levels.ts (curveView); ui/src/routes/(app)/level/+page.svelte (Planned)
- **Resolution:** Built as written (owner, 2026-12-24).
- **Screens:** [Estimated level, several medications](screens/level-several/README.md)

### GB-73

**New topic stops the reminders on every phone that has the old one, and does not say so** · content · this repository · **fixed**

- **Seen:** One tap on New topic changes the topic. The toast says "New topic made", and neither the toast nor the page says that the ntfy app has to subscribe to the new one. Without JavaScript the answer is a page without a redirect, so a reload makes a further topic (read in the code).
- **Why it matters:** Reminders stop, silently, and a dose is missed.
- **Fix:** A line beside the button, before and after the change: "After a new topic, subscribe to it in the ntfy app. The old one gets no more reminders." The actions of this page answer with a redirect, as the record forms do. Owner question: may Notifications say this beside New topic?
- **Code:** ui/src/routes/(app)/notifications/+page.svelte:142; ui/src/routes/(app)/notifications/+page.server.ts (ntfy_new)
- **Resolution:** Built: a sentence under the buttons says to subscribe to the new topic, and the page’s buttons answer with a redirect, so a reload repeats nothing (owner, 2026-12-24).
- **Screens:** [Toast: New topic made](screens/ntfy-toast-topic/README.md), [Notifications, ntfy on](screens/notifications-ntfy/README.md)

### GB-74

**"Planned" is drawn for a medication that has no schedule** · visual · this repository · **fixed**

- **Seen:** Home says "Ozempic · No schedule" and right below draws a dashed curve to 30 December under the word "Planned". On Level a medication without a schedule gets the dashed part too as soon as another one has a schedule (read in the code).
- **Why it matters:** Nothing is planned. Spec 8.2 gives planned points to a curve with a schedule, level.md says that a paused one has no planned part.
- **Fix:** Without an active schedule the curve ends at now, on Home and on Level. When no curve has a plan, the time axis ends at now too, so no half of the chart is empty, and the now line and the word "Planned" are left out.
- **Code:** api/internal/service/levels.go:386-408 (homeLevel, usualIntervalDay) and level.Series; ui/src/lib/components/LevelChart.svelte
- **Resolution:** Built in the API: the curve of a medication without a running schedule ends at now.
- **Screens:** [Home after logging a dose, with the toast](screens/dose-logged-toast/README.md)

### GB-75

**On the right half of the weight chart a dose label stands over the period before it** · visual · this repository · **fixed**

- **Seen:** A label right of the middle is written to the left of its line. "2.5 mg" stands over the points the legend calls "Before the first dose", "5 mg" over those of 2.5 mg, and over six months "1.7 mg" over those of 1 mg.
- **Why it matters:** The label names the wrong dose for the points under it, and which weight belongs to which dose is what the chart is for.
- **Fix:** A label always starts at its line and runs to the right. Where the next label or the edge leaves no room, it is left out and the legend carries it (GB-18).
- **Code:** ui/src/lib/components/WeightChart.svelte (the anchor of the dose labels, x > W / 2)
- **Resolution:** Built as written.
- **Screens:** [Weight, in maintenance, stones and pounds](screens/weight-maintenance/README.md), [Weight, six months](screens/weight-six-months/README.md)

### GB-79

**The error summary is drawn unlike the design** · consistency · kit · **fixed**

- **Seen:** A red box with red text stands above the fields. The design's alert has a black edge and black text. The words are right: glpbuddy passes "Check the fields with a message." itself.
- **Why it matters:** Red is the only colour of the app, and one refusal looks more serious than another.
- **Fix:** Default title "Check the fields with a message." and the Alert look; only the field messages stay --destructive.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/form-error-summary/form-error-summary.svelte
- **Same cause as:** KIT-10
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md), [Log dose from Home, refused: the sheet is gone](screens/dose-log-refused/README.md), [Log dose from Timeline, refused in the sheet](screens/dose-log-refused-sheet/README.md), [Late or early question sheet, refused](screens/dose-question-refused/README.md), [Add water sheet, refused](screens/intake-add-refused/README.md), [Turn on maintenance sheet, nothing typed](screens/maintenance-err-blank/README.md), [Add medication sheet, something else, refused](screens/medication-add-custom-refused/README.md), [Add medication sheet, nothing chosen](screens/medication-err-none/README.md), [Question sheet, answered elsewhere in the meantime](screens/question-err-lapsed/README.md), [Schedule sheet, refused](screens/schedule-refused/README.md), [Log side effect sheet, refused](screens/side-effect-log-refused/README.md), [Add weight sheet, refused](screens/weight-add-refused/README.md), [Add weight sheet, a date before 2000](screens/weight-err-early/README.md), [Add weight sheet, a weight out of range](screens/weight-err-range/README.md)

### GB-80

**A user with no role shows an empty cell** · content · kit · **fixed**

- **Seen:** alexandra.montgomery has nothing under Roles, while Active is repeated on every row.
- **Why it matters:** It is the account whose Home says something untrue (GB-05), and the list does not show that a role is missing.
- **Fix:** Say "No roles", and show a badge only for Disabled.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte
- **Same cause as:** KIT-17
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Users](screens/admin-users/README.md)

### GB-81

**The names of groups are grey beside bold field names** · consistency · kit · **fixed**

- **Seen:** On Log dose "Site" and "When" are grey and light, "Amount", "Date" and "Note" black and bold.
- **Why it matters:** The name of a group looks less important than the name of a field inside it.
- **Fix:** The Fieldset of KIT-35 draws every group's legend in the label style; RadioGroup uses it. ThemeSheet hides its legend, which repeats the title. Changes COMPONENTS section 3. In glpbuddy: "When", "What did you feel?", "Include", "Show" and "Counts as" are written by the app and take the same Fieldset.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/radio-group/radio-group.svelte
- **Same cause as:** KIT-20
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Log dose sheet](screens/dose-log/README.md), [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md), [Edit dose sheet](screens/dose-edit/README.md), [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md), [Add weight sheet](screens/weight-add/README.md), [Log side effect sheet](screens/side-effect-log/README.md), [Export](screens/export/README.md), [Timeline](screens/timeline/README.md)

### GB-82

**Reset password lays its buttons out unlike other sheets** · consistency · kit · **fixed**

- **Seen:** Set password stands over Cancel, both over the whole width. In every other sheet the two stand side by side.
- **Why it matters:** The same step looks different in one sheet.
- **Fix:** SetPasswordForm takes the footer (submit label, cancel) and uses the shared FormActions.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/[id]/password/+page.svelte.tmpl
- **Same cause as:** KIT-21
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Reset password sheet](screens/admin-users-password/README.md), [Reset password sheet, too short](screens/users-err-password/README.md)

### GB-84

**The current tab is marked by colour alone, and More never** · accessibility · kit · **fixed**

- **Seen:** On Home, Timeline and Insights the word of the current tab is black and the others are grey. On the other eleven pages no tab is marked.
- **Why it matters:** Most pages of this app are in More, so on a phone nothing says where one is but the title.
- **Fix:** The icon of the current tab sits in a pill with the selected look of KIT-04 (56 by 28 px, --accent, 1 px --primary). More is marked in the same way when the current entry is in its sheet, and gets aria-current="true"; its name stays "More". Changes the current item of DESIGN 3.1 and the Tab bar row of COMPONENTS 10.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/app-shell/app-shell.svelte:187
- **Same cause as:** KIT-31
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Home](screens/home/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Timeline](screens/timeline/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Insights](screens/insights/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Weight](screens/weight/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Medications](screens/medications/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Estimated level](screens/level/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Profile](screens/profile/README.md) (phone-360-light, phone-390-light, phone-390-dark)

### GB-85

**One thing has several names** · content · kit · **fixed**

- **Seen:** The button on the sign-in page says "Sign in with SSO"; Users and Account say "single sign-on". The second password field is "Repeat the password" in one form and "Repeat the new password" in another.
- **Why it matters:** A person who is told to use single sign-on looks for those words.
- **Fix:** "Repeat the password" where there is one password, "Repeat the new password" where there is a current one. "Sign in with single sign-on" on the sign-in button.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte; ui/packages/tenant-kit-ui/src/lib/screens/LoginScreen.svelte:75
- **Same cause as:** KIT-37
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Sign in](screens/login/README.md), [Reset password sheet](screens/admin-users-password/README.md), [Add user sheet](screens/admin-users-add/README.md)

### GB-86

**A failed save on a page is told in a toast that leaves** · state · kit · **fixed**

- **Seen:** Add weight as a page, with the service down: the values stay and a toast says that nothing was saved. After 6 s it is gone and the form looks as if all were well.
- **Why it matters:** Whoever looks up a moment later sees a filled form and no message.
- **Fix:** FormFrame, as a page, registers itself the way FormSheet does and shows the same alert above the form, "Couldn't save." and the reason; the submit button is the retry, and the alert goes at the next submit. That is what PATTERNS P1 has for the page. A failure that has a place on the page is said there (KIT-33 for Disable); only a failed Undo has none, and it moves to toast.failure, whose "Try again" posts the Undo again. DESIGN 4.3 gets that wording in place of "only when no sheet is open". When a sheet over such a page closes, the page is registered again: registerSheet holds one value today and lets it go with the sheet. In glpbuddy: the pages without FormFrame are GB-02.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts:182; ui/packages/tenant-kit-ui/src/lib/patterns/drawer.ts (registerSheet)
- **Same cause as:** KIT-38
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Toast: a failed save on the full-page form, the API is down](screens/weight-toast-failed/README.md)

### GB-87

**A field says its rule twice when it is broken** · content · kit · **fixed**

- **Seen:** "At least 16 characters" stands under the password and, below it, "Use at least 16 characters".
- **Why it matters:** Two lines for one rule, and the grey one reads as if it were still to come.
- **Fix:** The kit's password fields leave their hint out while the field has the message that says the same rule: in SetPasswordForm, in Add user, and in Change password once it has the hint of KIT-36. Field itself stays as it is, with both lines: elsewhere the hint says something that the message does not, such as a unit or a time zone (glpbuddy), and must stay while a person corrects the value. The date of the sample loses its hint with KIT-44.
- **Code:** ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte:63; go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl:72
- **Same cause as:** KIT-43
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Reset password sheet, too short](screens/users-err-password/README.md), [Add user sheet, refused](screens/admin-users-add-refused/README.md)

### GB-88

**Buttons change sides between dialogs and sheets** · consistency · kit · **fixed**

- **Seen:** From 768 px the question Unlink has Cancel on the left and Unlink on the right. The sheets have their action on the left and Cancel on the right.
- **Why it matters:** The place that cancels in one confirms in the other.
- **Fix:** The action first and Cancel second everywhere, in the source order too, as PATTERNS P2 lists them. The component puts the focus on Cancel when a destructive dialog opens; today it is on the dialog's box.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/alert-dialog/alert-dialog-footer.svelte:16; ui/packages/tenant-kit-ui/src/lib/components/dialog/dialog-footer.svelte:16
- **Same cause as:** KIT-45
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Unlink single sign-on dialog](screens/admin-users-unlink/README.md) (tablet-768-light, desktop-1280-light, desktop-1280-dark, desktop-1920-light)

### GB-89

**Words from the code on people's screens** · content · kit · **fixed**

- **Seen:** "New subject" and "their sso-sub" in Change single sign-on; "defined in code" and names such as "tenantkit_users:manage" on Roles.
- **Why it matters:** The administrator of a household app does not know these words.
- **Fix:** "The id your sign-in provider gives this person (its sso-sub claim)" keeps the term an administrator needs to look up. Roles: "Roles come with the app and cannot be changed here." Scopes keep their code, because a script needs it; a sentence beside it waits for KIT-32.
- **Code:** go/scaffold/templates/ui-sso/kit/ui/src/routes/(app)/admin/users/[id]/relink/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/screens/RolesScreen.svelte
- **Same cause as:** KIT-46
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Change single sign-on sheet](screens/admin-users-relink/README.md), [Roles](screens/admin-roles/README.md)

### GB-90

**The kit's refused forms have no summary** · state · kit · **fixed**

- **Seen:** Add user, Reset password and Change password show a message at the field and nothing above the form, while the app's own forms start with "Check the fields with a message."
- **Why it matters:** The same refusal is told in two ways within one app.
- **Fix:** FormErrorSummary above the fields of the kit's form pages and of Change password, with the wording and look of KIT-10. Focus goes to the first refused field (PATTERNS P1): the summary takes it only when none of its errors names a field, and role="alert" announces it either way. COMPONENTS 2 ("that takes focus") changes with it. The fields of these forms get an id, which the summary links to. A new refusal clears an older "Couldn't save" alert, in FormSheet and FormFrame. The summary itself moves the focus, to the first field that its errors name, so a form that uses it gets this without code of its own.
- **Code:** go/scaffold/templates/ui-local/kit/ui/src/routes/(app)/admin/users/new/+page.svelte.tmpl; ui/packages/tenant-kit-ui/src/lib/patterns/SetPasswordForm.svelte; ui/packages/tenant-kit-ui/src/lib/screens/AccountScreen.svelte; ui/packages/tenant-kit-ui/src/lib/components/form-error-summary/form-error-summary.svelte
- **Same cause as:** KIT-50
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Add user sheet, refused](screens/admin-users-add-refused/README.md), [Reset password sheet, too short](screens/users-err-password/README.md), [Account, the two new passwords differ](screens/account-err-mismatch/README.md)

### GB-92

**The text in the charts shrinks on a narrow phone and with large text** · accessibility · this repository · **fixed**

- **Seen:** The labels are part of the drawing, which is as wide as its card. The design allows 11 px for the numbers of an axis and 12 px for all other text. Measured, smallest number / smallest other text: 10.2 / 11.2 px at 360 px, 8.9 / 9.7 px at 320 px. With 200 % text the card gets narrower and the chart's text smaller: 9.2 / 10.1 px at 390 px.
- **Why it matters:** A person who needs larger text gets smaller text here.
- **Fix:** The drawing uses the card's side padding too where the card has less room than the drawing needs.
- **Code:** ui/src/lib/chart.ts; ui/src/lib/components/LevelChart.svelte; ui/src/lib/components/WeightChart.svelte
- **Resolution:** Built. Now 11.2 / 12.2 px at 360 px, and 11.1 / 12.1 px at 390 px with 200 % text. Still a little below the rule: 9.8 / 10.7 px at 320 px, 10.1 / 11.0 px at 360 px with 200 % text, and 8.7 / 9.4 px at 768 px with 200 % text. "Chart data" holds every number at full size there. Found after the audit, while its fixes were checked.
- **Screens:** [Home](screens/home/README.md) (phone-360-light, reflow-320-light), [Home, several medications, a dose due and a question](screens/home-busy/README.md) (phone-360-light, reflow-320-light), [Home, a medication without a schedule](screens/home-no-schedule/README.md) (phone-360-light, reflow-320-light), [Estimated level](screens/level/README.md) (phone-360-light, reflow-320-light), [Estimated level, several medications](screens/level-several/README.md) (phone-360-light, reflow-320-light), [Estimated level, three months with side effects](screens/level-side-effects/README.md) (phone-360-light, reflow-320-light), [Weight](screens/weight/README.md) (phone-360-light, reflow-320-light), [Weight, chart data open](screens/weight-data/README.md) (phone-360-light, reflow-320-light), [Weight, six months](screens/weight-six-months/README.md) (phone-360-light, reflow-320-light), [Weight, in maintenance, stones and pounds](screens/weight-maintenance/README.md) (phone-360-light, reflow-320-light), [Weight, the goal is reached: the maintenance offer](screens/weight-offer/README.md) (phone-360-light, reflow-320-light)

## Polish

### GB-44

**A toast does not always repeat the name of the action** · content · this repository · **fixed**

- **Seen:** Log dose answers "Dose logged" and Add weight "Weight added", but Log side effect answers "Side effect saved". Rename answers "Name renamed".
- **Why it matters:** DESIGN 9.2: an action keeps one name through the flow.
- **Fix:** "Side effect logged" (and "Side effects logged"), and "Name changed".
- **Code:** ui/src/routes/(app)/side-effects/new/+page.svelte:19; ui/src/routes/(app)/side-effects/names/+page.svelte (messageOf)
- **Resolution:** Built as written.
- **Screens:** [Toast: Side effect saved, after logging one](screens/side-effect-toast-logged/README.md), [Toast: Side effects saved, after logging two](screens/side-effect-toast-several/README.md), [Toast: Name renamed](screens/names-toast-renamed/README.md)

### GB-45

**Dots are left over where a row wraps** · visual · this repository · **fixed**

- **Seen:** On a phone the second line of each site starts with "· last used", and each side effect leaves a "·" at the end of its date.
- **Why it matters:** The dot parts two things on one line. At the start or the end of a line it looks like a mistake, in every row of two pages.
- **Fix:** Below 768 px put the parts in two blocks without a dot between them; keep the dot within a block.
- **Code:** ui/src/routes/(app)/sites/+page.svelte (list); ui/src/routes/(app)/side-effects/+page.svelte (entries)
- **Resolution:** Built as written.
- **Screens:** [Injection sites](screens/sites/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Injection sites, all switched off, refused](screens/sites-refused/README.md) (phone-360-light, phone-390-light, phone-390-dark), [Side effects](screens/side-effects/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light), [Side effects, all](screens/side-effects-all/README.md) (phone-360-light, phone-390-light, phone-390-dark, tablet-768-light)

### GB-46

**"0 days after a dose" for the same day** · content · this repository · **fixed**

- **Seen:** Side effects and Level write "0 days after a dose of Wegovy".
- **Why it matters:** It reads like a gap in the data.
- **Fix:** "the same day as a dose of Wegovy". It says nothing about a cause, as rule 7 asks. Owner question: may both pages say "the same day as a dose of …" for 0 days?
- **Code:** ui/src/routes/(app)/side-effects/+page.svelte and ui/src/routes/(app)/level/+page.svelte (the "after" words)
- **Resolution:** Built: "the same day as a dose of …" (owner, 2026-12-24).
- **Screens:** [Side effects](screens/side-effects/README.md), [Side effects, all](screens/side-effects-all/README.md), [Estimated level, three months with side effects](screens/level-side-effects/README.md)

### GB-47

**Straight and typographic apostrophes are mixed** · content · this repository · **fixed**

- **Seen:** Two sentences use ’ ("This dose is no longer due, so it can’t be skipped."), about 25 use ' ("The date can't be before 2000."), and A reminder says "Dose due" has straight quotes.
- **Why it matters:** DESIGN 9.6 asks for typographic ones.
- **Fix:** Replace them in the app's copy in one change, with a test that finds a straight one in visible text.
- **Code:** visible strings in ui/src/
- **Resolution:** Built in the app’s pages. No word of a fixed sentence changes. "Dose due" keeps the straight quotation marks of its page spec, and the text of the PDF is unchanged.
- **Screens:** [Skip sheet, the dose is no longer due](screens/skip-err-gone/README.md), [Add weight sheet, a date before 2000](screens/weight-err-early/README.md), [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md), [Notifications, off on this device](screens/notifications-off/README.md)

### GB-48

**The list of medications mixes brands with lower-case substances** · content · this repository · **fixed**

- **Seen:** Between "Wegovy (semaglutide, injection)" and "Mounjaro (tirzepatide, injection)" stands "semaglutide (injection)", and so for the other substances. Nothing says when to pick that line.
- **Why it matters:** It looks like a slip in the list, and someone with a generic or compounded product cannot tell that it is meant for them.
- **Fix:** "Semaglutide, no brand (injection)", after the brands of the same substance.
- **Code:** the choices of ui/src/routes/(app)/medications/new/+page.server.ts
- **Resolution:** Built as written.
- **Screens:** [Add medication sheet](screens/medication-add/README.md), [Add medication, as a page (no-JS route)](screens/medication-add-page/README.md), [Add medication sheet, nothing chosen](screens/medication-err-none/README.md)

### GB-67

**Toasts differ in height and in their full stop** · consistency · kit · **fixed**

- **Seen:** The app's toasts are 33 px high and end without a full stop ("Dose saved"); "drew disabled.", with Undo, is 56 px high and ends with one.
- **Why it matters:** Two styles for one element.
- **Fix:** A toast of one phrase has no full stop; the fixed failure sentences keep theirs. One minimum height, 48 px. One toast at a time: the package exports a toast that clears the one before, which the kit's own code does by hand and two tenants forget.
- **Code:** ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte; ui/packages/tenant-kit-ui/src/lib/components/toaster/toaster.svelte
- **Same cause as:** KIT-40
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Toast: a user disabled, with Undo](screens/users-toast-disabled/README.md), [Toast: after Undo](screens/users-toast-undone/README.md), [Toast: Dose saved](screens/dose-toast-saved/README.md)

### GB-68

**From 768 px a toast is centred on the window, not on the page** · layout · kit · **fixed**

- **Seen:** At 768 px the toast runs from about 206 to 562 px and lies across the border of the side navigation, which ends at 225 px.
- **Why it matters:** It belongs to the page, and at this width it looks misplaced.
- **Fix:** From 768 px the toaster is moved by half the width of the side navigation, to the middle of the main column. svelte-sonner fixes `left: 50%` above 600 px and ignores the offset there, so the shell sets it in CSS on the container. While a sheet or a dialog is open, with `bare` (KIT-58) and on a phone it stays in the middle of the window, where the sheet is. COMPONENTS 8 says so.
- **Code:** ui/packages/tenant-kit-ui/src/lib/components/toaster; app-shell/app-shell.svelte; ui/design-system/COMPONENTS.md 8
- **Same cause as:** KIT-62
- **Resolution:** Fixed by tenant kit v1.7.0.
- **Screens:** [Toast: Dose saved](screens/dose-toast-saved/README.md) (tablet-768-light), [Toast: Schedule saved](screens/schedule-toast-saved/README.md) (tablet-768-light), [Toast: Medication archived](screens/medication-toast-archived/README.md) (tablet-768-light), [Toast: Weight saved](screens/weight-toast-saved/README.md) (tablet-768-light), [Toast: Protein added](screens/intake-toast-added/README.md) (tablet-768-light)

### GB-76

**Times break inside the number at 320 px** · layout · this repository · **fixed**

- **Seen:** On Timeline a long row squeezes its time: "08:4 / 7", "18:2 / 0". 320 px is also what a 1280 px window shows at 400 % zoom.
- **Why it matters:** A time in two pieces has to be put together again.
- **Fix:** whitespace-nowrap and shrink-0 on the time.
- **Code:** ui/src/routes/(app)/timeline/+page.svelte (the time of a row)
- **Resolution:** Built as written.
- **Screens:** [Timeline](screens/timeline/README.md) (reflow-320-light)

### GB-77

**The dates under the level chart can be a day off** · content · this repository · **fixed**

- **Seen:** The chart writes the dates of its axis in UTC, while the figures of the page use the person's time zone. Read in the code; on this bench the two are close enough that no picture shows a difference.
- **Why it matters:** West or east of Greenwich the axis can name the day before or after the dose above it.
- **Fix:** Pass the person's time zone to the chart. The dates of the weight chart are calendar days and stay as they are.
- **Code:** ui/src/lib/components/LevelChart.svelte:76-77 (fmtDate)
- **Resolution:** Built as written.
- **Screens:** [Estimated level](screens/level/README.md)

### GB-78

**Your devices does not mark the device in the person's hand** · usability · this repository · **fixed**

- **Seen:** With reminders on, "This device" says On with Turn off, and the list below holds the same browser again with Remove, which does the same. Nothing says that the two are one.
- **Why it matters:** Someone who tidies the list turns off the reminders of the device in use.
- **Fix:** The row says "This device", as the list on Account does, and its button is the Turn off above; Remove stands on the other rows only.
- **Code:** ui/src/routes/(app)/notifications/+page.svelte:108-118
- **Resolution:** Built, but Remove stays on the row of the device in the person’s hand, as its page spec draws it (owner, 2026-12-23).
- **Screens:** [Notifications, just turned on](screens/notifications-on/README.md)

### GB-83

**Home spends a line on "Signed in as", and an administrator's Home says the app's name twice** · redundancy · this repository · **fixed**

- **Seen:** Under the title every Home says "Signed in as riley", which Account says too. For an administrator and for an account without a role the title is "glpbuddy", under the same word in the bar.
- **Why it matters:** On a phone the line takes the place of the next dose; for the one person of a phone it says nothing new.
- **Fix:** The page is the app's own. Its title is "Home" for everyone, and the line goes with the kit's release that takes it out of the generated tests, which welcome.md names as the reason for it. Welcome keeps it: there a new person checks the account.
- **Code:** ui/src/routes/(app)/+page.svelte:14,19,46
- **Same cause as:** KIT-23
- **Resolution:** Built with tenant kit v1.7.0.
- **Screens:** [Home](screens/home/README.md), [Home, what the first screen holds](screens/home-first-view/README.md), [Home, several medications, a dose due and a question](screens/home-busy/README.md), [Home, an account that manages people](screens/home-manager/README.md), [Home, an account with no role](screens/home-no-role/README.md)

### GB-91

**Nothing says what a role allows where it is given** · content · kit · **deferred**

- **Seen:** The Roles sheet and Add user offer "admin" and "member" without a word about them.
- **Why it matters:** An administrator who forgets "member" gives a person an app without a record (GB-05).
- **Fix:** A role gets a description of one line in api/acl/roles.yaml, an additive field on tenantkit.identity.v1.Role, and it is shown under the name in the Roles sheet, in Add user and on the Roles page.
- **Code:** go/acl/roles.go; proto/tenantkit/identity/v1/admin.proto; ui/packages/tenant-kit-ui/src/lib/screens/UsersScreen.svelte
- **Same cause as:** KIT-32
- **Resolution:** KIT-32 is put to the owner: a new input that every app has to write, and a new field in the contract, for a refinement.
- **Screens:** [Roles sheet of a user](screens/admin-users-roles/README.md), [Add user sheet](screens/admin-users-add/README.md)

## Screens

| Screen | Route | Screenshots | critical | major | minor | polish |
|---|---|---|---|---|---|---|
| [Sign in](screens/login/README.md) | `/login` | 10 | 0 | 0 | 1 | 0 |
| [Sign in, wrong password](screens/login-refused/README.md) | `/login` | 10 | 0 | 0 | 1 | 0 |
| [Sign in, nothing typed](screens/login-err-blank/README.md) | `/login` | 5 | 0 | 0 | 1 | 0 |
| [Sign in, too many attempts (the answer made in the browser)](screens/login-err-limit/README.md) | `/login` | 5 | 0 | 0 | 1 | 0 |
| [Sign in, the API is down](screens/login-err-server/README.md) | `/login` | 5 | 0 | 0 | 1 | 0 |
| [Unknown page, signed in](screens/not-found/README.md) | `/no-such-page` | 12 | 0 | 1 | 0 | 0 |
| [An entry that does not exist](screens/entry-not-found/README.md) | `/weight/no-such-entry` | 10 | 0 | 1 | 0 | 0 |
| [A medication that does not exist](screens/medication-err-not-found/README.md) | `/medications/no-such-medication` | 5 | 0 | 1 | 0 | 0 |
| [A member opens the users page](screens/no-access-admin/README.md) | `/admin/users` | 5 | 0 | 1 | 0 | 0 |
| [An administrator without a record opens Weight](screens/no-access-record/README.md) | `/` | 5 | 0 | 0 | 1 | 0 |
| [An account with no role opens Timeline](screens/no-access-role/README.md) | `/` | 5 | 0 | 1 | 0 | 0 |
| [The API cannot be reached](screens/api-down/README.md) | `/` | 10 | 0 | 1 | 0 | 0 |
| [Home, loaded while the API is down](screens/load-err-home/README.md) | `/` | 5 | 0 | 1 | 0 | 0 |
| [Timeline, opened from the menu while the API is down](screens/nav-err-timeline/README.md) | `/timeline` | 5 | 0 | 1 | 0 | 0 |
| [Account](screens/account/README.md) | `/account` | 12 | 0 | 1 | 1 | 0 |
| [Account, the two new passwords differ](screens/account-err-mismatch/README.md) | `/account` | 5 | 0 | 0 | 1 | 0 |
| [Account, the current password is wrong](screens/account-err-wrong/README.md) | `/account` | 5 | 0 | 0 | 1 | 0 |
| [More sheet](screens/more-sheet/README.md) | `/account` | 6 | 0 | 2 | 2 | 0 |
| [More sheet, a person with both roles](screens/more-sheet-both/README.md) | `/` | 5 | 0 | 2 | 1 | 0 |
| [More sheet, an administrator without a record](screens/more-sheet-admin/README.md) | `/` | 4 | 0 | 1 | 1 | 0 |
| [Side navigation, a person with both roles](screens/side-nav-both/README.md) | `/sites` | 10 | 0 | 1 | 1 | 0 |
| [Change theme sheet](screens/theme-sheet/README.md) | `/account` | 10 | 0 | 0 | 0 | 0 |
| [Users](screens/admin-users/README.md) | `/admin/users` | 12 | 1 | 2 | 2 | 0 |
| [Add user sheet](screens/admin-users-add/README.md) | `/admin/users/new` | 10 | 0 | 0 | 2 | 1 |
| [Add user, as a page (no-JS route)](screens/admin-users-add-page/README.md) | `/admin/users/new` | 10 | 0 | 0 | 0 | 0 |
| [Add user sheet, refused](screens/admin-users-add-refused/README.md) | `/admin/users/new` | 10 | 0 | 0 | 3 | 0 |
| [Roles sheet of a user](screens/admin-users-roles/README.md) | `/admin/users` | 10 | 0 | 0 | 0 | 1 |
| [Reset password sheet](screens/admin-users-password/README.md) | `/admin/users/[id]/password` | 10 | 0 | 0 | 2 | 0 |
| [Change single sign-on sheet](screens/admin-users-relink/README.md) | `/admin/users/[id]/relink` | 10 | 0 | 1 | 1 | 0 |
| [Unlink single sign-on dialog](screens/admin-users-unlink/README.md) | `/admin/users` | 10 | 0 | 0 | 1 | 0 |
| [Roles](screens/admin-roles/README.md) | `/admin/roles` | 12 | 0 | 1 | 2 | 0 |
| [Add user sheet, the username is taken](screens/users-err-duplicate/README.md) | `/admin/users/new` | 5 | 0 | 0 | 1 | 0 |
| [Reset password sheet, too short](screens/users-err-password/README.md) | `/admin/users/[id]/password` | 5 | 0 | 0 | 3 | 0 |
| [Users, the last administrator cannot be disabled](screens/users-err-last-admin/README.md) | `/admin/users` | 5 | 1 | 0 | 0 | 0 |
| [Toast: a user disabled, with Undo](screens/users-toast-disabled/README.md) | `/admin/users` | 5 | 1 | 0 | 0 | 1 |
| [Toast: after Undo](screens/users-toast-undone/README.md) | `/admin/users` | 5 | 1 | 0 | 0 | 1 |
| [Toast: User added](screens/users-toast-added/README.md) | `/admin/users` | 5 | 1 | 0 | 0 | 0 |
| [Toast: Password reset](screens/users-toast-password/README.md) | `/admin/users` | 5 | 1 | 0 | 0 | 0 |
| [Home](screens/home/README.md) | `/` | 10 | 0 | 4 | 6 | 1 |
| [Home, what the first screen holds](screens/home-first-view/README.md) | `/` | 10 | 0 | 1 | 0 | 1 |
| [Home, several medications, a dose due and a question](screens/home-busy/README.md) | `/` | 10 | 0 | 2 | 3 | 1 |
| [Home, first sign-in: the welcome form](screens/home-welcome/README.md) | `/` | 10 | 0 | 0 | 2 | 0 |
| [Home, welcome form refused](screens/home-welcome-refused/README.md) | `/` | 10 | 0 | 0 | 2 | 0 |
| [Home, no medication yet](screens/home-no-medication/README.md) | `/` | 12 | 0 | 1 | 0 | 0 |
| [Home, a medication without a schedule](screens/home-no-schedule/README.md) | `/` | 10 | 0 | 2 | 1 | 0 |
| [Home, an account that manages people](screens/home-manager/README.md) | `/` | 10 | 0 | 0 | 1 | 1 |
| [Home, an account with no role](screens/home-no-role/README.md) | `/` | 10 | 0 | 1 | 0 | 1 |
| [Timeline](screens/timeline/README.md) | `/timeline` | 10 | 0 | 3 | 5 | 1 |
| [Timeline, what the first screen holds](screens/timeline-first-view/README.md) | `/timeline` | 10 | 0 | 0 | 1 | 0 |
| [Timeline, custom range](screens/timeline-custom/README.md) | `/timeline?range=custom&from=2026-12-03&to=2026-12-09` | 10 | 0 | 0 | 1 | 0 |
| [Timeline, nothing in the range](screens/timeline-nothing/README.md) | `/timeline?range=custom&from=2020-01-01&to=2020-01-05` | 10 | 0 | 0 | 0 | 0 |
| [Timeline, nothing logged yet](screens/timeline-empty/README.md) | `/timeline` | 12 | 0 | 0 | 2 | 0 |
| [Log dose sheet](screens/dose-log/README.md) | `/doses/new?medication=[id]` | 11 | 0 | 3 | 4 | 0 |
| [Log dose sheet, scrolled to Save](screens/dose-log-end/README.md) | `/doses/new?medication=[id]` | 11 | 1 | 1 | 0 | 0 |
| [Log dose from Home, refused: the sheet is gone](screens/dose-log-refused/README.md) | `/doses/new` | 10 | 0 | 1 | 1 | 0 |
| [Log dose from Timeline, refused in the sheet](screens/dose-log-refused-sheet/README.md) | `/doses/new` | 11 | 0 | 1 | 3 | 0 |
| [Log dose sheet, several medications](screens/dose-log-several/README.md) | `/doses/new` | 11 | 0 | 3 | 0 | 0 |
| [Log dose, as a page (no-JS route)](screens/dose-log-page/README.md) | `/doses/new` | 10 | 1 | 3 | 3 | 0 |
| [Edit dose sheet](screens/dose-edit/README.md) | `/doses/[id]` | 11 | 1 | 2 | 3 | 0 |
| [Edit dose sheet, delete confirm](screens/dose-edit-delete/README.md) | `/doses/[id]` | 11 | 0 | 0 | 0 | 0 |
| [Skip this dose sheet](screens/dose-skip/README.md) | `/medications/[id]/schedule/occurrences/[id]/skip` | 10 | 0 | 0 | 1 | 0 |
| [Late or early question sheet](screens/dose-question/README.md) | `/doses/[id]/question` | 10 | 0 | 0 | 0 | 0 |
| [Late or early question sheet, refused](screens/dose-question-refused/README.md) | `/doses/[id]/question` | 10 | 0 | 0 | 1 | 0 |
| [Question sheet, answered elsewhere in the meantime](screens/question-err-lapsed/README.md) | `/doses/[id]/question` | 5 | 0 | 0 | 2 | 0 |
| [Skip sheet, the dose is no longer due](screens/skip-err-gone/README.md) | `/medications/[id]/schedule/occurrences/[id]/skip` | 5 | 0 | 0 | 2 | 1 |
| [Home after logging a dose, with the toast](screens/dose-logged-toast/README.md) | `/` | 10 | 0 | 2 | 1 | 0 |
| [Toast: Dose saved](screens/dose-toast-saved/README.md) | `/timeline` | 5 | 0 | 0 | 0 | 2 |
| [Toast: Dose deleted](screens/dose-toast-deleted/README.md) | `/timeline` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Dose skipped](screens/dose-toast-skipped/README.md) | `/` | 5 | 0 | 1 | 2 | 0 |
| [Toast: Answer saved](screens/dose-toast-answer/README.md) | `/` | 5 | 0 | 1 | 0 | 0 |
| [Log dose sheet, no amount and a date in the future](screens/dose-err-blank/README.md) | `/doses/new` | 6 | 0 | 1 | 4 | 1 |
| [Log dose sheet from Home, saved while the API is down, seen from Save](screens/dose-err-server/README.md) | `/doses/new?medication=[id]` | 7 | 0 | 1 | 0 | 0 |
| [Log dose: the dose is stored, but the answer is lost](screens/dose-lost-answer/README.md) | `/doses/new?medication=[id]` | 6 | 1 | 0 | 0 | 0 |
| [Toast: Dose logged, after signing in again, though no dose was stored](screens/session-ended-toast/README.md) | `/` | 5 | 1 | 0 | 0 | 0 |
| [Medications](screens/medications/README.md) | `/medications` | 10 | 0 | 0 | 3 | 0 |
| [Medications, several and an archived one](screens/medications-several/README.md) | `/medications` | 10 | 0 | 0 | 1 | 0 |
| [Medications, eight active](screens/medications-full/README.md) | `/medications` | 10 | 0 | 0 | 0 | 0 |
| [Medications, none yet](screens/medications-empty/README.md) | `/medications` | 12 | 0 | 0 | 0 | 0 |
| [Add medication sheet](screens/medication-add/README.md) | `/medications/new` | 13 | 0 | 0 | 0 | 1 |
| [Add medication sheet, one chosen](screens/medication-add-chosen/README.md) | `/medications/new` | 11 | 1 | 0 | 0 | 0 |
| [Add medication sheet, something else, refused](screens/medication-add-custom-refused/README.md) | `/medications/new` | 11 | 0 | 0 | 2 | 0 |
| [Add medication, as a page (no-JS route)](screens/medication-add-page/README.md) | `/medications/new` | 12 | 0 | 1 | 0 | 1 |
| [Edit medication sheet, from the catalogue](screens/medication-edit/README.md) | `/medications/[id]` | 10 | 0 | 0 | 1 | 0 |
| [Edit medication sheet, your own](screens/medication-edit-custom/README.md) | `/medications/[id]` | 10 | 0 | 0 | 0 | 0 |
| [Toast: Medication added](screens/medication-toast-added/README.md) | `/medications` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Medication saved](screens/medication-toast-saved/README.md) | `/medications` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Medication archived](screens/medication-toast-archived/README.md) | `/medications` | 5 | 0 | 0 | 1 | 1 |
| [Toast: Medication deleted](screens/medication-toast-deleted/README.md) | `/medications` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Medication restored](screens/medication-toast-restored/README.md) | `/medications` | 5 | 0 | 0 | 1 | 0 |
| [Add medication, a ninth one, refused by the server](screens/medication-err-limit/README.md) | `/medications/new` | 5 | 0 | 1 | 1 | 0 |
| [Medications, restoring a ninth one, refused](screens/medication-err-restore/README.md) | `/medications` | 5 | 0 | 0 | 1 | 0 |
| [Add medication sheet, nothing chosen](screens/medication-err-none/README.md) | `/medications/new` | 6 | 0 | 0 | 1 | 1 |
| [Schedule sheet](screens/schedule-edit/README.md) | `/medications/[id]/schedule` | 11 | 0 | 0 | 2 | 0 |
| [Schedule sheet, scrolled to Save](screens/schedule-edit-end/README.md) | `/medications/[id]/schedule` | 11 | 1 | 0 | 0 | 0 |
| [Schedule sheet, a new schedule](screens/schedule-new/README.md) | `/medications/[id]/schedule` | 11 | 0 | 0 | 1 | 0 |
| [Schedule sheet, refused](screens/schedule-refused/README.md) | `/medications/[id]/schedule` | 11 | 0 | 0 | 2 | 0 |
| [Schedule, as a page (no-JS route)](screens/schedule-page/README.md) | `/medications/[id]/schedule` | 10 | 0 | 1 | 1 | 0 |
| [Toast: Schedule saved](screens/schedule-toast-saved/README.md) | `/medications` | 5 | 0 | 0 | 0 | 1 |
| [Toast: Schedule paused](screens/schedule-toast-paused/README.md) | `/medications` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Schedule resumed](screens/schedule-toast-resumed/README.md) | `/medications` | 5 | 0 | 0 | 0 | 0 |
| [Weight](screens/weight/README.md) | `/weight` | 10 | 0 | 2 | 6 | 0 |
| [Weight, six months](screens/weight-six-months/README.md) | `/weight?range=6m` | 10 | 0 | 0 | 4 | 0 |
| [Weight, chart data open](screens/weight-data/README.md) | `/weight` | 10 | 0 | 0 | 3 | 0 |
| [Weight, in maintenance, stones and pounds](screens/weight-maintenance/README.md) | `/weight?range=6m` | 10 | 0 | 0 | 5 | 0 |
| [Weight, the goal is reached: the maintenance offer](screens/weight-offer/README.md) | `/weight?range=3m` | 10 | 0 | 0 | 4 | 0 |
| [Weight, one entry in the range](screens/weight-one/README.md) | `/weight?range=week` | 10 | 0 | 0 | 2 | 0 |
| [Weight, none yet](screens/weight-empty/README.md) | `/weight` | 10 | 0 | 0 | 0 | 0 |
| [Add weight sheet](screens/weight-add/README.md) | `/weight/new` | 10 | 1 | 0 | 2 | 0 |
| [Add weight sheet, refused](screens/weight-add-refused/README.md) | `/weight/new` | 10 | 0 | 0 | 2 | 0 |
| [Add weight sheet, no connection](screens/weight-add-offline/README.md) | `/weight/new` | 10 | 0 | 0 | 0 | 0 |
| [Edit weight sheet, delete confirm](screens/weight-edit/README.md) | `/weight/[id]` | 10 | 0 | 0 | 0 | 0 |
| [Weight after adding one, with the toast](screens/weight-added-toast/README.md) | `/weight` | 10 | 0 | 0 | 0 | 0 |
| [Toast: Weight saved](screens/weight-toast-saved/README.md) | `/weight` | 5 | 0 | 0 | 0 | 1 |
| [Toast: Weight deleted](screens/weight-toast-deleted/README.md) | `/weight` | 5 | 0 | 0 | 0 | 0 |
| [Toast: a failed save on the full-page form, the API is down](screens/weight-toast-failed/README.md) | `/weight/new` | 5 | 0 | 0 | 1 | 0 |
| [Add weight sheet, a date before 2000](screens/weight-err-early/README.md) | `/weight/new` | 5 | 0 | 0 | 1 | 1 |
| [Add weight sheet, a weight out of range](screens/weight-err-range/README.md) | `/weight/new` | 5 | 0 | 0 | 1 | 0 |
| [Add weight sheet, saved while the API is down](screens/weight-err-server/README.md) | `/weight/new` | 5 | 0 | 0 | 0 | 0 |
| [Add weight, opened while the API is down](screens/sheet-err-open/README.md) | `/weight/new` | 5 | 0 | 2 | 0 | 0 |
| [Add weight, opened with no connection](screens/sheet-err-offline/README.md) | `/weight/new` | 5 | 0 | 2 | 0 | 0 |
| [Estimated level](screens/level/README.md) | `/level` | 10 | 0 | 0 | 5 | 1 |
| [Estimated level, three months with side effects](screens/level-side-effects/README.md) | `/level?range=3m&effects=1` | 10 | 0 | 0 | 4 | 1 |
| [Estimated level, how it is worked out and the chart data](screens/level-worked-out/README.md) | `/level` | 10 | 0 | 0 | 1 | 0 |
| [Estimated level, several medications](screens/level-several/README.md) | `/level?range=1m` | 10 | 0 | 1 | 4 | 0 |
| [Estimated level, no medication](screens/level-empty/README.md) | `/level` | 10 | 0 | 0 | 0 | 0 |
| [Estimated level, no dose yet](screens/level-no-dose/README.md) | `/level` | 12 | 0 | 0 | 0 | 0 |
| [Side effects](screens/side-effects/README.md) | `/side-effects` | 10 | 0 | 0 | 3 | 2 |
| [Side effects, all](screens/side-effects-all/README.md) | `/side-effects?range=all` | 10 | 0 | 0 | 1 | 2 |
| [Side effects, none yet](screens/side-effects-empty/README.md) | `/side-effects` | 10 | 0 | 0 | 0 | 0 |
| [Log side effect sheet](screens/side-effect-log/README.md) | `/side-effects/new` | 11 | 0 | 0 | 2 | 0 |
| [Log side effect sheet, scrolled to Save](screens/side-effect-log-end/README.md) | `/side-effects/new` | 11 | 1 | 0 | 0 | 0 |
| [Log side effect sheet, refused](screens/side-effect-log-refused/README.md) | `/side-effects/new` | 11 | 0 | 0 | 1 | 0 |
| [Edit side effect sheet](screens/side-effect-edit/README.md) | `/side-effects/[id]` | 11 | 0 | 0 | 0 | 0 |
| [Your own names](screens/side-effect-names/README.md) | `/side-effects/names` | 12 | 0 | 0 | 2 | 0 |
| [Your own names, removal refused](screens/side-effect-names-refused/README.md) | `/side-effects/names` | 10 | 0 | 0 | 0 | 0 |
| [Your own names, none yet](screens/side-effect-names-empty/README.md) | `/side-effects/names` | 12 | 0 | 0 | 1 | 0 |
| [Toast: Side effect saved, after logging one](screens/side-effect-toast-logged/README.md) | `/side-effects` | 5 | 0 | 0 | 0 | 1 |
| [Toast: Side effects saved, after logging two](screens/side-effect-toast-several/README.md) | `/side-effects` | 5 | 0 | 0 | 0 | 1 |
| [Toast: Side effect deleted](screens/side-effect-toast-deleted/README.md) | `/side-effects` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Name added](screens/names-toast-added/README.md) | `/side-effects/names` | 5 | 0 | 0 | 2 | 0 |
| [Toast: Name renamed](screens/names-toast-renamed/README.md) | `/side-effects/names` | 5 | 0 | 0 | 0 | 1 |
| [Toast: Name removed](screens/names-toast-removed/README.md) | `/side-effects/names` | 5 | 0 | 0 | 1 | 0 |
| [Your own names, a blank name](screens/names-err-blank/README.md) | `/side-effects/names` | 5 | 0 | 0 | 0 | 0 |
| [Your own names, a name used twice](screens/names-err-duplicate/README.md) | `/side-effects/names` | 5 | 0 | 0 | 1 | 0 |
| [Your own names, thirty names, the most allowed](screens/names-err-limit/README.md) | `/side-effects/names` | 5 | 0 | 0 | 1 | 0 |
| [Your own names, added while the API is down](screens/names-err-server/README.md) | `/side-effects/names` | 5 | 0 | 2 | 0 | 0 |
| [Intake](screens/intake/README.md) | `/intake` | 10 | 0 | 0 | 3 | 0 |
| [Intake, nothing logged and no targets](screens/intake-empty/README.md) | `/intake` | 12 | 0 | 0 | 0 | 0 |
| [Add protein sheet](screens/intake-add/README.md) | `/intake/new?kind=protein` | 10 | 1 | 0 | 1 | 0 |
| [Add water sheet, refused](screens/intake-add-refused/README.md) | `/intake/new?kind=water` | 10 | 0 | 0 | 1 | 0 |
| [Edit intake sheet](screens/intake-edit/README.md) | `/intake/[id]` | 10 | 0 | 0 | 0 | 0 |
| [Intake after a quick add of water](screens/intake-water-toast/README.md) | `/intake` | 10 | 0 | 0 | 2 | 0 |
| [Toast: Protein added](screens/intake-toast-added/README.md) | `/intake` | 5 | 0 | 0 | 0 | 1 |
| [Toast: Protein saved](screens/intake-toast-saved/README.md) | `/intake` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Protein deleted](screens/intake-toast-deleted/README.md) | `/intake` | 5 | 0 | 0 | 0 | 0 |
| [Intake, a quick add of water while the API is down](screens/intake-err-server/README.md) | `/intake` | 5 | 0 | 2 | 0 | 0 |
| [Injection sites](screens/sites/README.md) | `/sites` | 10 | 0 | 1 | 2 | 1 |
| [Injection sites, none used yet](screens/sites-unused/README.md) | `/sites` | 10 | 0 | 1 | 0 | 0 |
| [Injection sites, no injections](screens/sites-no-injection/README.md) | `/sites` | 12 | 0 | 0 | 1 | 0 |
| [Injection sites, all switched off, refused](screens/sites-refused/README.md) | `/sites` | 10 | 0 | 1 | 1 | 1 |
| [Injection sites, saved while the API is down](screens/sites-err-server/README.md) | `/sites` | 5 | 0 | 2 | 0 | 0 |
| [Injection sites, saved with no connection](screens/sites-err-offline/README.md) | `/sites` | 5 | 0 | 2 | 0 | 0 |
| [Insights](screens/insights/README.md) | `/insights` | 10 | 0 | 2 | 4 | 0 |
| [Insights, since the start](screens/insights-since-start/README.md) | `/insights?range=start` | 10 | 0 | 1 | 1 | 0 |
| [Insights, custom range refused](screens/insights-refused/README.md) | `/insights?range=custom&from=2026-05-01&to=2026-01-01` | 10 | 0 | 0 | 1 | 0 |
| [Insights, several medications](screens/insights-several/README.md) | `/insights` | 10 | 0 | 1 | 3 | 0 |
| [Insights, nothing logged](screens/insights-empty/README.md) | `/insights` | 10 | 0 | 0 | 1 | 0 |
| [Recap](screens/recap/README.md) | `/recap` | 10 | 0 | 0 | 1 | 0 |
| [Recap, several medications and maintenance](screens/recap-several/README.md) | `/recap` | 10 | 0 | 0 | 0 | 0 |
| [Recap, too little to recap](screens/recap-empty/README.md) | `/recap` | 12 | 0 | 0 | 1 | 0 |
| [Export](screens/export/README.md) | `/export` | 10 | 0 | 0 | 3 | 0 |
| [Export, nothing ticked, refused](screens/export-refused/README.md) | `/export?pdf=no_sections` | 10 | 0 | 0 | 1 | 0 |
| [Export, a range over 366 days](screens/export-err-long/README.md) | `/export?pdf=too_long` | 5 | 0 | 0 | 0 | 0 |
| [Export, another export is running (the reason word opened directly)](screens/export-err-busy/README.md) | `/export?data=running&format=json` | 5 | 0 | 0 | 0 | 0 |
| [Export, the PDF asked for while the API is down](screens/export-err-server/README.md) | `/export/pdf` | 5 | 0 | 2 | 0 | 0 |
| [Notifications, off on this device](screens/notifications-off/README.md) | `/notifications` | 10 | 0 | 0 | 3 | 1 |
| [Notifications, just turned on](screens/notifications-on/README.md) | `/notifications` | 10 | 0 | 0 | 2 | 1 |
| [Notifications, blocked by the browser](screens/notifications-blocked/README.md) | `/notifications` | 10 | 0 | 0 | 1 | 0 |
| [Notifications, an iPhone without the app installed](screens/notifications-iphone/README.md) | `/notifications` | 10 | 0 | 0 | 0 | 0 |
| [Notifications, ntfy on](screens/notifications-ntfy/README.md) | `/notifications` | 10 | 0 | 0 | 2 | 0 |
| [Toast: Reminders off for this device](screens/notifications-toast-off/README.md) | `/notifications` | 5 | 0 | 0 | 1 | 0 |
| [Toast: Device removed](screens/notifications-toast-removed/README.md) | `/notifications` | 5 | 0 | 0 | 1 | 0 |
| [Toast: ntfy on](screens/ntfy-toast-on/README.md) | `/notifications` | 5 | 0 | 0 | 0 | 0 |
| [Toast: New topic made](screens/ntfy-toast-topic/README.md) | `/notifications` | 5 | 0 | 0 | 1 | 0 |
| [Toast: Topic copied](screens/ntfy-toast-copied/README.md) | `/notifications` | 5 | 0 | 0 | 0 | 0 |
| [Toast: ntfy off](screens/ntfy-toast-off/README.md) | `/notifications` | 5 | 0 | 0 | 0 | 0 |
| [Notifications, an eleventh device, refused by the server](screens/notifications-err-limit/README.md) | `/notifications` | 5 | 0 | 0 | 3 | 0 |
| [Notifications, the browser cannot subscribe](screens/notifications-err-subscribe/README.md) | `/notifications` | 5 | 0 | 0 | 2 | 0 |
| [Notifications, a device removed while the API is down](screens/notifications-err-server/README.md) | `/notifications` | 5 | 0 | 2 | 0 | 0 |
| [Profile](screens/profile/README.md) | `/profile` | 10 | 0 | 1 | 4 | 0 |
| [Profile, maintenance on, other units](screens/profile-maintenance/README.md) | `/profile` | 10 | 0 | 0 | 1 | 0 |
| [Profile, refused](screens/profile-refused/README.md) | `/profile` | 10 | 0 | 1 | 1 | 0 |
| [Profile, right after Save](screens/profile-saved/README.md) | `/profile` | 10 | 0 | 1 | 1 | 0 |
| [Profile, saved while the API is down](screens/profile-err-server/README.md) | `/profile` | 5 | 0 | 2 | 0 | 0 |
| [Profile, saved with no connection](screens/profile-err-offline/README.md) | `/profile` | 5 | 0 | 2 | 0 | 0 |
| [Turn on maintenance sheet](screens/maintenance-on/README.md) | `/profile/maintenance` | 10 | 1 | 0 | 1 | 0 |
| [Edit maintenance sheet](screens/maintenance-edit/README.md) | `/profile/maintenance` | 10 | 0 | 0 | 0 | 0 |
| [Turn off maintenance sheet](screens/maintenance-off/README.md) | `/profile/maintenance/off` | 10 | 0 | 0 | 0 | 0 |
| [Turn on maintenance sheet, nothing typed](screens/maintenance-err-blank/README.md) | `/profile/maintenance` | 5 | 0 | 0 | 2 | 0 |
| [Toast: Maintenance on](screens/maintenance-toast-on/README.md) | `/profile` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Maintenance saved](screens/maintenance-toast-saved/README.md) | `/profile` | 5 | 0 | 0 | 0 | 0 |
| [Toast: Maintenance off](screens/maintenance-toast-off/README.md) | `/profile` | 5 | 0 | 0 | 0 | 0 |
| [Erase everything I recorded](screens/erase/README.md) | `/profile/erase` | 12 | 0 | 1 | 1 | 0 |
| [Erase everything I recorded, wrong username](screens/erase-refused/README.md) | `/profile/erase` | 10 | 0 | 1 | 0 | 0 |
| [Erase everything I recorded, single sign-on did not confirm](screens/erase-sso-failed/README.md) | `/profile/erase?sso=1` | 5 | 0 | 1 | 0 | 0 |
| [After Erase everything I recorded: the sign-in page](screens/erase-done/README.md) | `/login` | 5 | 0 | 0 | 1 | 0 |
| [Erase a record](screens/manage-erase/README.md) | `/manage/erase` | 10 | 0 | 0 | 2 | 0 |
| [Erase a record, confirm](screens/manage-erase-confirm/README.md) | `/manage/erase/[id]` | 10 | 0 | 0 | 0 | 0 |
| [Erase a record, confirm refused](screens/manage-erase-refused/README.md) | `/manage/erase/[id]` | 10 | 0 | 0 | 0 | 0 |
| [Erase a record, done](screens/manage-erase-done/README.md) | `/manage/erase?erased=1` | 5 | 0 | 0 | 0 | 0 |
