# Afrigoals test and acceptance report

Baseline review 3 December 2026. This report distinguishes source inspection, automated checks, integration evidence and production acceptance.

## Phase 0 change

Only the nine requested documentation files are introduced on codex/academy-pilot-readiness. The audit inspects the existing API, frontend and AI working copy. Existing user AI edits and frontend .claude/ are preserved. No production migration, import, real academy-child fixture or deployment is performed.

## Baseline checks

| Check | Command or evidence | Result |
| --- | --- | --- |
| Backend regression | go test ./... with academy/country integration DSN unset | PASS |
| Frontend regression | node --test tests/*.test.cjs | PASS — 46 tests |
| Frontend lint | node node_modules/next/dist/bin/next lint | FAIL — existing react/no-unescaped-entities errors plus hook/image warnings |
| Frontend type checking | node node_modules/typescript/bin/tsc --noEmit --incremental false | PASS |
| Frontend production build | NEXT_TELEMETRY_DISABLED=1 with node node_modules/next/dist/bin/next build | PASS — all 66 pages generated |
| Requirement/document coverage | 63 PDF IDs plus MST-01 through MST-17, cross-links and source evidence validation | PASS — 63 PDF IDs, 17 master IDs and nine files, with valid relative links |
| Database migrations/restore | No schema change in Phase 0 | Not executed; isolated rehearsal required before structural release |
| Browser/Playwright acceptance | Existing e2e suites inspected | Not executed in Phase 0 |
| AI/GPU/video benchmark | Existing source and tests inspected, user working changes preserved | Not executed; no academy accuracy claim |
| Production/security audit | Local source findings F-01 through F-08 | Remote state and full penetration tests not verified |

Frontend tests cover API origin/rewrites, countries, event unassignment, timeline races, national squad availability, player data/profile refresh/portfolio, review aids and scout routing. These tests do not prove all target safeguarding permissions or academy end-to-end operation.

The Next configuration skips lint during build, so build passage cannot substitute for an explicit lint result. Some integration tests require a DB environment variable and select existing records. Do not point those tests at production academy data. Run implementation integration checks against disposable synthetic data.

## Pilot acceptance scenarios

Every scenario below is Planned and remains unpassed until an implementation task records actual evidence.

| Test ID | Requirements | Scenario and expected result |
| --- | --- | --- |
| AT-01 | CMP-01/02 | Create one academy with multiple age-category teams and competition entries through the existing-style UI |
| AT-02 | CMP-01/03 | Configure season eligibility, duration, squad/substitution and points rules; invalid academy entries rejected without changing legacy fixtures |
| AT-03 | CMP-04, PLY-01 | Preview/commit synthetic CSV and XLSX imports, reject duplicates/invalid IDs/dates, retry without duplicate people |
| AT-04 | PLY-01–07, MST-03 | Register/update a full synthetic passport with all eleven sections and optional representation |
| AT-05 | PLY-04/05, DAT-03 | Concurrent school and academy memberships work independently and retain dated history |
| AT-06 | DAT-01/02, ACC-05/06 | One Person holds player/coach or referee/manager profiles without a duplicate permanent identity |
| AT-07 | TRF-01/02, PLY-08 | Transfer or promote a player, preserving ID/UUID, past lineups, team/shirt affiliations and performance history |
| AT-08 | TRF-01/02, DAT-03 | Concurrent/retried/future-effective movements remain consistent and cannot prematurely change current affiliation |
| AT-09 | REF-01/02/03 | Register a referee, qualification and configurable match role, then assign them to a fixture |
| AT-10 | REF-04/05 | Verified decision events produce correct role-specific counts/rates; unknown responsibility remains unavailable |
| AT-11 | STF-01, MAT-01/02/03 | Change current staff/team membership and verify historical match appointments/appearances remain correct |
| AT-12 | ANA-01/02/03, MAT-04 | Upload rights-cleared fixture footage, tag/correct/unassign, verify and publish a traceable revision |
| AT-13 | MST-08, ACC-01–04 | Generate four audience reports from the same approved synthetic match revision and shared metric values |
| AT-14 | SEC-01/02, ACC-05 | Organisation/record/field deny tests cover all access-matrix roles, nested payloads, exports and AI inputs |
| AT-15 | SEC-02/03/04 | Photo, footage and document publication/download requires current rights/consent and records sensitive access |
| AT-16 | TRF-05, SEC-02 | Minor recruitment enquiry uses a verified adult/institutional intermediary |
| AT-17 | ACC-08 | Manual trial/package activation, expiry, revocation and institutional grants enforced on the backend |
| AT-18 | ACC-07, MST-13 | FUFA monthly totals use agreed coverage/completeness/usage denominators and suppress restricted PII |
| AT-19 | SEC-03, MST-11 | Backup, migrate, validate, restore and compare permanent identities/history on isolated staging |
| AT-20 | ANA-01, MST-01/15 | Existing senior competitions, national call-ups, availability, uploads, unassignment and recipient-specific report regression pass |
| AT-21 | ANA-02, SEC-04 | Independently reviewed synthetic/rights-cleared benchmark records event precision/recall and sample definitions |
| AT-22 | SEC-01/03 | No direct static/model/R2 artifact path bypasses protected academy access, including revoked sessions/grants |

## Evidence to record per implementation module

Record task/requirement IDs, commit, exact commands, fixture seed/version, migration versions, expected/actual results, permission coverage, screenshots where useful, failure output, remaining issues and reviewer. Mark external/GPU/production tests unverified until run. Do not replace unknown counts with zero or interpret descriptive referee statistics as decision-quality measurements.

## Baseline lint limitation

The explicit lint command fails on existing unescaped apostrophes in about, registration, legacy/demo match pages and several components. Hook dependency and image warnings also exist. These files were unchanged by Phase 0. Correct touched-file regressions during implementation and include remaining baseline cleanup in B13.


## Implemented module checks — 3 December 2026

- `go test ./...` passes after the new modules and nested privacy middleware (database integrations skip unless the explicit fixture variable is present).
- Isolated local PostgreSQL 17 fixture: `AFRIGOALS_ACADEMY_TEST_DATABASE_URL` restricted by the helper to localhost and the disposable `academy_pilot_test` database. Each integration uses a unique rolled-back schema. Migrations 24–27 up/down/up preserve seeded player UUID/club and historical shirt 7.
- `TestAcademyFoundationIntegration`: multi-squad organisation, configured season/category, arbitrary seven-player rules, version retention, invalid/mismatched entries, ownership denies. Passed.
- `TestScopedGrantIntegration`: unapproved professional role has no team access; explicit club read scope, foreign club deny, revoke/expiry and two audit entries. Passed.
- `TestPrivatePassportIntegration`: scout denial, measurement validation, independent school/honour persistence, client cannot self-verify identity, unchanged UUID/club, private audit, guardian requires scoped grant AND verified authority; guardian edits denied. Passed.
- `TestProfessionalAppointmentsIntegration`: shared Person supports multiple professional roles, duplicate referee appointment rejected, active registration required, staff relationship must cover match date, historic appointments retained, scout denied. Passed.
- `TestNestedPlayerPrivacy`: own authorised DOB retained; foreign and unidentified dates/photos removed recursively. Passed.
- Frontend `tsc --noEmit --incremental false` passes with new academy, passport and professional screens.
- Chrome Playwright: academy rule/entry workflow and 22 development previews passed (2 tests); restricted passport education workflow and 390px overflow check passed (1 test). Synthetic HTTP interception avoids real private data or email/model calls.

These are module checks, not full pilot acceptance. Import, full transfer/loan workflows, audience reports, consent/publication/private artifacts, role-switch/invitation interfaces, referee statistics, subscriptions, FUFA metrics, restore/benchmark and full final regression remain unverified/incomplete.
