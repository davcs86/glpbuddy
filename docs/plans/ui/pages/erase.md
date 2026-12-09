# Erase my record

Route: `/profile/erase`. A page of its own, never a dialog. Spec 5.5.

## Content, in order

```text
Erase everything I recorded                (h1)
‹ Profile

This deletes everything you recorded: medications, doses, weights, side effects,
intake, schedules, reminders on your devices and your profile. It cannot be undone.
Copies inside the server's backups disappear as those backups expire.

{one of, by what the kit allows — spec 5.5, owner to confirm:}
  Your account is deleted too, and you are signed out.
  | Your account stays, empty. Ask an administrator to disable it if you no longer want it.

Want a copy first?  [ Export my data ]

Type your username to confirm   [__________]
{fresh sign-in or current password, if the kit offers one to tenant pages — spec 5.5}
[ Erase everything I recorded ]
```

## States
Default; username does not match; done ("Everything you recorded was erased.").
