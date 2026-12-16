# Erase a disabled person's record

Route: `/manage/erase`. Spec 5.5. **Owner to confirm** (spec 19): the page exists only if the administrator
may erase a disabled person's record. Needs `record:erase_disabled`, which only `admin` holds; outside the kit's `admin/`. The list comes from the
kit's `AdminService.ListUsers` (username and disabled flag only); erasing calls `EraseDisabledUserRecord`.

## Content, in order

```text
Erase a record                             (h1)

You can erase what a disabled person recorded without seeing it.
You will not see what it held, how much there was, or when it was written.

Disabled people
  {username}                         [ Erase… ]
  {username}                         [ Erase… ]

— Erase… (its own confirm page) —
Erase everything {username} recorded? It cannot be undone. Copies in the server's backups
disappear as those backups expire.
Type the username to confirm   [__________]
[ Erase their record ]
```

## Must never appear
Whether a person has a record at all, any count, any date other than none, a display name.

## States
No disabled people; done ("Erased."; the same answer whether there was anything to erase).
