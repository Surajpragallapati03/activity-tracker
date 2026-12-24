# Activity Tracker - Project Status

## Project

Internal activity tracker for a team of fewer than 50 users.

## Stack

- Backend: Go 1.24, Gin, PostgreSQL, golang-migrate, JWT, Google OAuth
- Frontend: React, TypeScript, Vite, Tailwind, React Router, TanStack Query/Table, Axios, shadcn/ui
- Production: Vercel + Render + Neon PostgreSQL

## Production

- Frontend: https://activity-tracker-xi-inky.vercel.app
- Backend: https://activity-tracker-api-ufap.onrender.com
- Google OAuth: Working
- Neon PostgreSQL: Production database
- Default Admin: Seeded

**BRD v1.0 (below) has been implemented and verified against a local Docker Postgres only.** Production has NOT been migrated or deployed. Migrations `000012`–`000014` are pending against Neon until a separate, explicitly approved deployment.

## Activity Chain

```
Info -> Invite -> Plan
```

Closings, FG Invites and FeelGoods were removed completely in BRD v1.0 (schema, backend, frontend). There is no archive of their data; recovery depends on operational backups taken before migration `000012`, not an application feature.

## Completed

- Authentication: Google OAuth + IR ID/password
- User management and hierarchy, including a person + all-descendants filter (`hierarchy_root_id` on `GET /users`)
- Infos, with a Response-driven Status enum (`invite` / `preinvite` / `reinfo`, editable override)
- Invites, with inline Create Plan / Edit Plan per row
- Plans, with pipeline status/remarks retained and generic status removed
- Dashboard metrics
- Pipeline Updates, including Individual/Team Telegram pipeline sharing
- KIV
- Individual Reports, Team Reports (Closings/FG Invites/FeelGoods metrics removed)
- Excel/CSV/PDF exports (columns realigned after metric removal)
- Light/Dark/System theme
- Profile/password management
- Plans Shown and DRs Hit metrics (increment is atomic with Plan creation, credited to the Plan's actual `ir_id` owner, never the logged-in creator)
- Daily Updates, now covering only Info/Invite/Plan

## BRD v1.0 — Implemented (23 Dec 2026)

Simplified the activity chain and added several targeted improvements. See git history for the full diff; summary by requirement:

| Req | Summary |
|---|---|
| BR-01 | Info `response` -> `status` mapping (A/AB->invite, B->preinvite, BC/C->reinfo); manual override preserved; applied in create/update/DKD/Daily Updates |
| BR-02 | Closings, FG Invites, FeelGoods removed end-to-end (routes, handlers, services, repos, models, tables) |
| BR-03 | `invites.status`, `invites.remarks` dropped |
| BR-04 | Invites list shows Create Plan / Edit Plan per row via a `plan_id` join; shared `CreatePlanModal` component (locked-context mode for the inline path); Plan create is transactional with the `plans_shown` increment |
| BR-05 | `plans.status` (generic) dropped; `pipeline_status` and `remarks` retained |
| BR-06 | Infos/Invites/Plans lists resolve `owner_name` via a `LEFT JOIN users` on the activity's own `ir_id` |
| BR-07 | `GET /users?hierarchy_root_id=` resolves a person + all descendants via a recursive CTE, authorized via the existing `CanAccessUser` check |
| BR-08 | User Status is a controlled Active/Inactive dropdown (backend validation already existed; frontend converted from free text) |
| BR-09 | Daily Updates reduced to Info/Invite/Plan only |
| BR-10 | Reports no longer show retired metrics or the Telegram preview |
| BR-11 | Telegram pipeline preview moved to Pipeline Updates, reusing `useTelegramPipelineMessage` unchanged; overlapping team verticals deduplicated by Plan ID |
| BR-12 | Plan Scheduler untouched |

### Migrations

| Version | File | Effect |
|---|---|---|
| 000012 | `drop_retired_activity_tables` | Drops `feel_goods`, `fg_invites`, `closings` (child-to-parent). Destructive — rows unrecoverable. |
| 000013 | `drop_retired_activity_columns` | Drops `invites.status`, `invites.remarks`, `plans.status`. Destructive — values unrecoverable. |
| 000014 | `normalize_info_status` | Data-only backfill of `infos.status` to the canonical enum from `response`. Down is a no-op; original free text unrecoverable. |

Applied and verified against local dev Postgres: 85 infos / 81 invites / 70 plans / 3 users retained throughout; all five pipeline states intact; all Info rows normalized (0 rows had an out-of-range `response`).

### Known limitations

- No automated test suite exists in this repository (no `*_test.go` files, no frontend test runner configured). Verification for this BRD was via `go build`/`go vet`, `tsc -b`/`vite build`/`oxlint`, and direct SQL verification against local data — not unit/integration tests. Adding a test framework was out of scope for this change.
- `backend/.env` was not read during this work (file permissions restricted it); all local migrations were applied by executing SQL directly against the Docker Postgres container, not via `go run ./cmd/server`. Confirm `.env` before next deploy.
- Down migrations for `000012`/`000013`/`000014` restore schema only, never the data that was present at drop time.
