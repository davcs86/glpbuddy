# Welcome

Route: `/`, as Home's content while the person has no profile (spec 6.1, 18, residual 4). Every other glpbuddy
page redirects to `/` until the profile exists, so until then the navigation holds Home, Account, Change theme and
Sign out only (audit, GB-32). Ruling (plan 1): not a page of its own; signing in lands on `/`.

## Content, in order

```text
Welcome to glpbuddy                        (h1)
Signed in as {username}                    (a new person checks the account here; Home does not say it)

Who can see what you record
  Only you, inside glpbuddy. Administrators manage accounts and cannot open records.
  The person who operates the server it runs on could read its database and its backups.
  {operator sentence: owner to confirm, spec 19}

Your time zone   [ Europe/Madrid ▾ ]       (prefilled from this browser when it can tell)
Weight  (•) kg  ( ) lb  ( ) st and lb
Height  (•) cm  ( ) ft and in
Water   (•) ml  ( ) US fl oz               (the choices of a unit side by side; owner, 2026-12-23)
[ Start ]
```

Fixed sentence under the time zone: "Due times and days follow this zone. You can change it later in Profile."

## States
Default; the browser's zone unknown (the list starts unselected and Start asks for one); a profile already
exists (Home shows the home itself).
