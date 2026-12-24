# Route map

Routes are the UI's (SvelteKit), all under `ui/src/routes/(app)/`. Plan numbers are the spec's section 16.
Every page reads and writes through `GlpbuddyService` (spec 6.4) as the signed-in person; `/manage/erase` is the
administrator's (`EraseDisabledUserRecord`, and the kit's `AdminService.ListUsers`). Every record page redirects to `/` while the person has no profile; Home then shows the welcome form, so that
signing in always lands on `/` as the kit's tests require.

| Page | Spec | Route(s) | Plan |
|---|---|---|---|
| Welcome | [pages/welcome.md](pages/welcome.md) | `/` (Home's form while the person has no profile) | 1 |
| Profile | [pages/profile.md](pages/profile.md) | `/profile` | 1 (goal: 5, targets: 8, maintenance: 12) |
| Erase my record | [pages/erase.md](pages/erase.md) | `/profile/erase`; when done `/erased`, public, outside `(app)/` | 1 |
| Erase a disabled person's record | [pages/manage-erase.md](pages/manage-erase.md) | `/manage/erase` (needs `record:erase_disabled`; owner to confirm) | 1 |
| Home | [pages/home.md](pages/home.md) | `/` | 3 (rows arrive with plans 4 to 8) |
| Medications | [pages/medications.md](pages/medications.md) | `/medications`, `/medications/new`, `/medications/[medication]` | 3 |
| Dose | [pages/dose.md](pages/dose.md) | `/doses/new[?medication=&occurrence=]`, `/doses/[dose]` | 3 (settling: 4) |
| Sites | [pages/sites.md](pages/sites.md) | `/sites` | 3 |
| Timeline | [pages/timeline.md](pages/timeline.md) | `/timeline` | 3 |
| Schedule | [pages/schedule.md](pages/schedule.md) | `/medications/[medication]/schedule` | 4 |
| Weight | [pages/weight.md](pages/weight.md) | `/weight`, `/weight/new`, `/weight/[entry]` | 5 |
| Estimated level | [pages/level.md](pages/level.md) | `/level` | 6 (overlay: 7) |
| Side effects | [pages/side-effects.md](pages/side-effects.md) | `/side-effects`, `/side-effects/new`, `/side-effects/[entry]`, `/side-effects/names` | 7 |
| Intake | [pages/intake.md](pages/intake.md) | `/intake`, `/intake/new?kind=`, `/intake/[entry]` | 8 |
| Notifications | [pages/notifications.md](pages/notifications.md) | `/notifications` | 9 |
| Insights | [pages/insights.md](pages/insights.md) | `/insights` | 10 |
| Export | [pages/export.md](pages/export.md) | `/export`, `/export/pdf`, `/export/data` | 10 |
| Recap | [pages/recap.md](pages/recap.md) | `/recap`, `/recap/pdf` | 12 |

Pages the kit owns (`/login`, `/logout`, `/account`, `/admin`, errors): [pages/kit-owned.md](pages/kit-owned.md).

Also served, with no page: the kit's health routes, and from plan 3 the web app manifest, the icons and the
service worker.

Every query parameter is an id, a date, a range name or an enumerated type. No route carries a name, a value
or a note (spec 13.4).

If the kit's shell needs a different route for the home page than `/`, plan 1 says so and this map follows.
