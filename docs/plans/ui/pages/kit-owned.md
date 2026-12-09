# Pages the kit owns

glpbuddy designs none of these and changes none of them; they come with `tenantkit new`. This file records
only what glpbuddy needs to be true of them. Each line is checked against the generated tree in plan 1
(spec 16) and raised with the owner if false.

| Kit page | What glpbuddy relies on |
|---|---|
| `/login`, `/logout` | Password and single sign-on as `AUTH_MODE` allows. A person the administrator neither created nor linked cannot sign in (`external_accounts: existing`). |
| `(app)/account/`, `account/tokens/` | Password change, linking single sign-on, personal access tokens. A token with `record.read` or `record.write` reaches its holder's own record only. |
| `(app)/admin/` (users, roles) | Create, disable and enable people; assign `admin` and `member`. **Shows nothing a person recorded, no display name, no last sign-in and no last activity.** |
| The app shell and navigation | Renders the entries of `ui/src/lib/nav.ts`; an account holding only `admin` sees the administration entry and none of glpbuddy's, and `/` shows it one card (spec 5.1). |
| Error pages | The same answer for another person's entry id as for an id that never existed; no id, value or name in the text. |

What glpbuddy adds beside them, on its own pages: the first-use card and the "Who can see what you record"
block (`pages/profile.md`), since the kit has no place to tell a new person what an administrator and an
operator can and cannot see.
