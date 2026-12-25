# Pages the kit owns

glpbuddy designs none of these and changes none of them; they come with `tenantkit new`. This file records
only what glpbuddy needs to be true of them. Each line was checked against kit v1.4.1's source and generated
tree on 2026-12-16 (spec, preamble), against v1.7.0 on 2026-12-24, and against v1.9.0 and v1.10.0 on 2026-12-25;
a kit upgrade re-checks it.

| Kit page | What glpbuddy relies on |
|---|---|
| `/login`, `/logout` | Password and single sign-on as `AUTH_MODE` allows. A person in `glpbuddy` and a role group gets an account at their first single sign-on; one in no role group is refused (`external_accounts: provision`). |
| `(app)/account/` | Password change, linking single sign-on, and "Signed in as {username}"; the kit's section of the person's own signed-in devices, which `ui/src/lib/slots/account.ts` places there. The token screen is not generated (`ui: {token_screen: false}`); personal access tokens reach nothing (spec 5.3). |
| `(app)/admin/` (users, roles) | Create, disable and enable people; assign `admin` and `member`, each with its line from `api/acl/roles.yaml` under its name **(owner, 2026-12-24)**. **Shows id, username, roles, disabled and the identity source only (`ManagedUser`): nothing a person recorded, no display name, no last sign-in, no activity.** Cannot delete a user. |
| The app shell and navigation | Renders the entries of `ui/src/lib/nav.ts`; an account holding only `admin` sees Home and the administration entries and none of glpbuddy's others, with Home, Users and More as its tabs **(owner, 2026-12-24)**, and `/` shows it one card (spec 5.1). |
| Error pages | The same answer for another person's entry id as for an id that never existed; no id, value or name in the text. |

What glpbuddy adds beside them, on its own pages: the first-use card and the "Who can see what you record"
block (`pages/profile.md`), since the kit has no place to tell a new person what an administrator and an
operator can and cannot see.
