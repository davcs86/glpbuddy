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

ntfy            (only when the server has ntfy)
                ntfy is a separate app that can show the same reminder. Anyone who has the topic can see it.
                Off  [ Turn on ]
                On: server {address} · topic {topic}  [ Copy ]  [ New topic ]  [ Turn off ]
                After a new topic, subscribe to it in the ntfy app. The old one gets no more reminders.
```

The two sentences: owner, 2026-12-24. Every button here answers with a redirect to the page, as the record forms do, so a
reload repeats nothing.

## States
- Server has no push configured: "Reminders by notification are not set up on this server. Due doses still
  show on Home."
- iPhone or iPad not installed: "Add glpbuddy to your Home Screen first, then open it from there and turn
  reminders on."
- Permission denied by the browser: how to allow it, in one sentence, and no button that cannot work.
- Browser without Web Push; on; off; ntfy absent, off, on.
