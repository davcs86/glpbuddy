# Notifications

Route: `/notifications`. Spec 11.

## Content, in order

```text
Notifications                              (h1)
This device     Off  [ Turn on reminders on this device ]   |   On · {label}  [ Turn off ]
A reminder says "Dose due" and nothing more. It never shows a medication or an amount.

Your devices    {label} · added {date}   [ Remove ]
                {label} · added {date} · This device   [ Remove ]      (this browser's row; owner, 2026-12-23)

Which doses remind you is set on each medication's schedule.      [ Medications ]

ntfy            Off  [ Turn on ]                              (only when the server has ntfy)
                On: server {address} · topic {topic}  [ Copy ]  [ New topic ]  [ Turn off ]
```

## States
- Server has no push configured: "Reminders by notification are not set up on this server. Due doses still
  show on Home."
- iPhone or iPad not installed: "Add glpbuddy to your Home Screen first, then open it from there and turn
  reminders on."
- Permission denied by the browser: how to allow it, in one sentence, and no button that cannot work.
- Browser without Web Push; on; off; ntfy absent, off, on.
