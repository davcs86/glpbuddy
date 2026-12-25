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
Default; with and without a single sign-on identity; single sign-on not confirmed or too old; username does not match.

**Done** is a page of its own, `/erased`, public and outside the signed-in pages, which names nobody (owner, 2026-12-24):

```text
glpbuddy                                   (h1, on Sign in's card)
Everything you recorded was erased. Your account is still there; signing in again starts an empty record.
[ Sign in ]
```

Both ways to erase end there, the username typed and the return from single sign-on. A person who is signed in is sent
to Home instead: nothing of theirs was erased. When the other sessions could not be ended, this browser is signed out
all the same and the page adds, over the button, "Your other devices may still be signed in." (review of 2026-12-25;
the sentence waits for the owner).
