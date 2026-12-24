# Profile

Route: `/profile`. Spec 5.2, 6.1, 6.2, 9.1, 9.4. The kit owns `/account` (password, single sign-on linking, signed-in devices, spec 5.3); this page holds only what is glpbuddy's and links there.

## Content, in order

```text
Profile                                    (h1)

You            Display name [______]
               Shown to you and printed on your PDF. Administrators do not see it.
Time and units Time zone [Europe/Madrid ▾]
               Weight  (•) kg  ( ) lb  ( ) st and lb
               Height  (•) cm  ( ) ft and in
               Water   (•) ml  ( ) US fl oz        (the choices of a unit side by side; owner, 2026-12-23)
Body           Height [____]  (optional; used only to show BMI)
               Goal weight [____]  (optional)
Maintenance    Off  [ Turn on… ]        |  On since {date}. Band {low} to {high}.  [ Edit ] [ Turn off ]
Daily targets  Protein [___] g   Calories [___] kcal   Water [___]   (each optional)

Sign-in        Password, single sign-on and your signed-in devices are on your account page.   [ Account ]
               (Light, Dark or Auto is the kit's "Change theme", in the menu, for this device.)
Your data      [ Export ]   [ Erase everything I recorded… ]

Who can see what you record
  Only you, inside glpbuddy. Administrators manage accounts and cannot open records.
  The person who operates the server it runs on could read its database and its backups.
  {operator sentence: owner to confirm, spec 19}
```

The last block is also shown once on the welcome page (`welcome.md`).

## Fixed words
- Under the time zone: "Due times and days follow this zone. Future doses keep their clock time in the new time zone.
  Past entries do not move." (owner, 2026-12-23)
- Turning maintenance on: "The weight chart will show a band instead of the distance to your goal. Nothing
  about your medications or reminders changes."
- After a save: a toast, "Profile saved" (without JavaScript the same words above the fields).
- Changing units: "Your entries are kept exactly as you typed them and shown in the new unit."

## States
Maintenance off
and on; no height (no BMI anywhere); an account holding only `admin` (this page is not in its navigation and
answers as any record page does for it).
