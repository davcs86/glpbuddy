# Erase my record

Route: `/profile/erase`. A page of its own, never a dialog. Spec 5.5.

## Content, in order

```text
Erase everything I recorded                (h1)
‹ Profile

This deletes everything you recorded: medications, doses, weights, side effects,
intake, schedules, reminders on your devices and your profile. It cannot be undone.
Copies inside the server's backups disappear as those backups expire.

Your account stays, empty: glpbuddy cannot delete accounts. You are signed out everywhere. Ask an
administrator to disable it if you no longer want it.            (owner to confirm, spec 19)

Want a copy first?  [ Export my data ]

Type your username to confirm   [__________]
[ Confirm with single sign-on ]          (only with a single sign-on identity, in oidc and both;
                                          a fresh sign-in, at most five minutes old — spec 5.5)
[ Erase everything I recorded ]
```

## States
Default; with and without a single sign-on identity; single sign-on not confirmed or too old; username does not match; done ("Everything you recorded was erased.").
