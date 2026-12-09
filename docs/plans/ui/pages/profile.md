# Profile

Route: `/profile`. Spec 5.2, 6.1, 6.2, 9.1, 9.4. The kit owns `/account` (password, single sign-on linking,
personal access tokens); this page holds only what is glpbuddy's and links there.

## Content, in order

```text
Profile                                    (h1)

You            Display name [______]
               Shown to you and printed on your PDF. Administrators do not see it.
Time and units Time zone [Europe/Madrid ▾]
               Weight  (•) kg  ( ) lb  ( ) st and lb
               Height  (•) cm  ( ) ft and in
               Water   (•) ml  ( ) US fl oz
Body           Height [____]  (optional; used only to show BMI)
               Goal weight [____]  (optional)
Maintenance    Off  [ Turn on… ]        |  On since {date}. Band {low} to {high}.  [ Edit ] [ Turn off ]
Daily targets  Protein [___] g   Calories [___] kcal   Water [___]   (each optional)
Appearance     Theme: System | Light | Dark        Accent: {named swatches, each with its name}
Sign-in        Password, single sign-on and access tokens are on your account page.   [ Account ]
Your data      [ Export ]   [ Erase everything I recorded… ]

Who can see what you record
  Only you, inside glpbuddy. Administrators manage accounts and cannot open records.
  The person who operates the server it runs on could read its database and its backups.
  {operator sentence: owner to confirm, spec 19}
```

The last block is also the whole of the **first-use card** on Home, shown once, before "Add your medication".

## Fixed words
- Changing the time zone: "Future doses keep their clock time in the new time zone. Past entries do not move."
- Turning maintenance on: "The weight chart will show a band instead of the distance to your goal. Nothing
  about your medications or reminders changes."
- Changing units: "Your entries are kept exactly as you typed them and shown in the new unit."

## States
First use (the row does not exist yet; defaults are shown and saved on the first change); maintenance off
and on; no height (no BMI anywhere); an account holding only `admin` (this page is not in its navigation and
answers as any record page does for it).
