# Welcome

Route: `/welcome`. Spec 6.1, 18 (residual 4). Every glpbuddy page redirects here while the person has no
profile; it creates one.

## Content, in order

```text
Welcome to glpbuddy                        (h1)

Who can see what you record
  Only you, inside glpbuddy. Administrators manage accounts and cannot open records.
  The person who operates the server it runs on could read its database and its backups.
  {operator sentence: owner to confirm, spec 19}

Your time zone   [ Europe/Madrid ▾ ]       (prefilled from this browser when it can tell)
Weight  (•) kg  ( ) lb  ( ) st and lb
Height  (•) cm  ( ) ft and in
Water   (•) ml  ( ) US fl oz
[ Start ]
```

Fixed sentence under the time zone: "Due times and days follow this zone. You can change it later in Profile."

## States
Default; the browser's zone unknown (the list starts unselected and Start asks for one); a profile already
exists (redirect to Home).
