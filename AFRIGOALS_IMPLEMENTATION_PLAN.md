# Afrigoals implementation plan

Planning baseline 3 December 2026. Production target 1 January 2027.

## Delivery approach

Extend the existing repositories and preserve current keys, APIs, design tokens and analysis entry points. The first implementation tranche combines academy configuration and the expanded passport with the privacy/history dependencies needed to use them safely. Each module includes backend checks, the existing UI components, synthetic fixtures and acceptance evidence.

The PDF delivery plan calls for scope and migration-plan confirmation by 6 December. This plan is the concrete review package for that step. Production deployment and merging into the production branch require explicit approval under master section 21. Actual FUFA rules, staff capacity and permissions remain external inputs. The dates below are targets with readiness gates, not evidence of completed functionality.

The user confirmed the master’s broader P0 scope on 3 December 2026. Proceed with the first tranche and its security/history dependencies. This is implementation authorisation, with production deployment and production merge still requiring explicit approval.

## Prioritised backlog

All tasks below are Planned unless explicitly marked Complete. Proposed file paths and migration identifiers describe future work and do not imply that files or endpoints exist.

| Task | Priority | Requirements | Deliverable and proposed files | Schema work | Dependencies | Acceptance |
| --- | --- | --- | --- | --- | --- | --- |
| B00 Complete | P0 | MST-02, MST-17 | Nine root documentation files, gap analysis, source inventory and branch | None | Primary PDF/master | Every source ID traced, user changes preserved and baseline results recorded |
| B01 | P0 | DAT-01/02, CMP-01/02, STF-01 | Person/organisation identities, academy parent for existing Club teams, staff membership foundation. models/person.go, models/organisation.go, services/organisations.go | Additive migration after current highest version | Reviewed identity mapping and B00 | One academy owns multiple teams; current IDs/UUIDs unchanged; unrelated organisations denied |
| B02 | P0 | CMP-01/03, MAT-01 | Seasons, configurable age categories, rule versions and team entries. Extend league/match services and existing create-league/create-match dialogs | Season/category/rule/entry tables and nullable legacy match links | B01 and official rule configuration | Admin creates competition/season/category through UI, invalid cross-season teams rejected, senior fixture still works |
| B03 | P0 | SEC-01/02, ACC-05/06, MST-06/09 | Scoped role grants, invitations/approval, restricted field DTOs and safeguarding foundations. Extend middleware, auth, User and response services | Role grants, memberships, consent and verified guardian links | B01 | No privileged organisation claim by name, revoked/foreign grants denied, exact DOB/school/contacts withheld from unauthorised nested/export/AI responses |
| B04 | P0 | PLY-01/02/03/04/05/06/07/09, MST-03/04/05 | Expanded passport fields, independent school records, basic staff/representation, honours and eleven sections. Extend player-review-panel, PlayerPortfolio and forms | Passport extensions, measurements, enrolments, representation, verification and honours | B01–B03 | One identity has academy and school concurrently, optional representation, all required sections usable and permission tested |
| B05 | P0 | DAT-03, TRF-01/02, PLY-08, MAT-02 | Dated registrations/movements, appearance records and historical projections. Extend TransferPlayer and report loaders | Registration/movement/appearance records, preserved legacy trigger history | B02–B04 | Transfer/promotion retains identity, historic team/shirt/stats survive, retries/concurrent moves stay consistent |
| B06 | P0 | CMP-04, PLY-01/02, SEC-02 | CSV/XLSX preview and transactional import using existing creation/registration services | Import-session/idempotency and row outcome records if required by chosen implementation | B03–B05 | Synthetic multi-team import flags duplicates and malformed dates/IDs, commit is retry-safe, rejected imports cannot leave orphan profiles |
| B07 | P0 | REF-01/02/03/04/05, MAT-03, MST-07 | Referee profiles, qualifications, configured official roles, staff/official match assignment and basic verified statistics | Professional/qualification and match appointment snapshots, optional official event references | B01–B03, B05 | Registered official assigned to fixture, role-specific history/counts verified, unknown responsibility remains unavailable |
| B08 | P0 | MAT-04, ANA-01/02/03/04, SEC-03/04 | Verified match revision, QA/reviewer scope, footage provenance/rights and protected academy media. Extend current review and upload/report paths | Verification/provenance, rights and audit records | B03, B05, B07 and rights decisions | Existing tagging/correction works; unpublished/unauthorised records and direct media/model bypasses denied; approved version traceable |
| B09 | P0 | CMP-03, ACC-01/02/03/04, MST-08 | Approved results/standings and four stakeholder report projections using shared performance services and existing charts/PDF engine | Publication/export metadata as required | B02, B05, B08 | Same synthetic verified match generates fan/media/scout/coach reports; coach recipient isolation and minor field redaction hold in downloads |
| B10 | P1 | TRF-03/04/05, STF-02/03, MAT-05 | Transfer consent/review, loans, professional passports and recruitment shortlists. Extend existing transfer/CV/profile UI | State transitions, loans and dated professional records | B03–B09 | Receiving/origin/consent roles enforced, no automatic federation approval, adult-routed minor enquiry |
| B11 | P1 | ACC-08, MST-14 | Configurable package/trial/individual/institutional subscriptions and manual activation | Packages, entitlements, subscription history | B03, B09 | Expiry/revocation enforced server-side, plan cannot override record permissions, no payment prerequisite |
| B12 | P1 | ACC-07, MST-13 | FUFA institutional metrics, monthly pilot output, usage/download evidence | Usage/evaluation records with agreed definitions | B08, B09, B11 | Coverage/completeness use explicit denominators, no unapproved PII, monthly evidence exported |
| B13 | P0 | SEC-01/02/03/04/05, MST-11/16 | Synthetic integration, migration/restore rehearsal, regression/performance checks and release guide | Isolated apply/rollback/restore evidence only | B01–B09; required selected P1 | All mandatory acceptance scenarios pass and outstanding production risks are signed off |

B03 is an enabling security dependency of B04. It should be developed alongside the first tranche rather than postponed until stakeholder dashboard work. The source audit findings F-01 through F-08 must be closed or explicitly accepted before academy onboarding. Existing working adult workflows require compatibility tests when policies change.

## Target milestones

| Target | Exit evidence | Work |
| --- | --- | --- |
| 6 December 2026 | Source gap analysis and confirmed scope/migration approach | B00, design review and external input owners |
| 10 December | Configurable academy/team/identity/registration foundations in isolated staging | B01–B05 first tranche |
| 14 December | Passport, transfer history, referee registration and match appointments accepted | B04–B07 |
| 19 December | First synthetic/rights-cleared verified end-to-end match with report | B08 and regression |
| 23 December | Four audience reports and backend access tests pass | B09 |
| 27 December | Selected P1 trial access and FUFA overview accepted | B10–B12 subject to capacity |
| 29 December | Safeguarding/security/accuracy/restore review complete | B13 |
| 31 December | Recorded production readiness decision and handover | Explicit approval and release evidence |
| 1 January 2027 | Approved deployment target | Runbook execution and smoke checks |

The P0 breadth is substantial for this period. Confirm staffing and operational scope early. Defer P2/P3 and optional P1 depth if required, while retaining P0 safeguarding, identity, history, verification and shared report requirements.

## Proposed non-destructive schema sequence

1. Inspect the migration version in the target environment with a read-only check. Repository head currently ends at 23. Reserve new numbers only after checking concurrent work.
2. Add Person, organisation and nullable links without replacing existing IDs or reclassifying legacy teams automatically.
3. Add seasons/categories/rules/entries with nullable legacy match links. Require explicit context only for new academy fixtures.
4. Add scoped grants, restricted passport records, consent/guardian records and audit infrastructure before sensitive data entry.
5. Add dated registrations, appearances, movements and staff/official appointments. Preserve legacy club-history rows and every historic match.
6. Add verified publication, rights and protected download metadata before audience release.
7. Backfill only verified mappings. Mark inferred or unknown dates/sources explicitly. Review ambiguous identities and relationships rather than merging by names.

Test up/down on a disposable synthetic database. A down migration that removes new populated records is not a production recovery plan. Production recovery should prefer application rollback and a forward correction with a tested backup available.

## Interface preview register

Every preview uses existing DashboardLayout/AppShell, cards, tables, forms, Tabs, dialogs, badges, CountrySelect, charts and responsive tokens. All 22 synthetic development previews are implemented at `/dashboard/admin/academy-preview` and are blocked outside development. They are layout previews; operational module completion is tracked separately.

| Preview | Screen | Existing component reuse | Requirement and key interaction |
| --- | --- | --- | --- |
| UI-01 | Competition selection | Existing Select, filter toolbar and fixtures table | CMP-01, season/category filters |
| UI-02 | Academy management | DataPage, create/edit club dialogs and tables | CMP-02/06, one academy with multiple squads |
| UI-03 | Academy player registration | AddPlayerDialog, CountrySelect and import preview table | CMP-04, PLY-01/02, validation and duplicate review |
| UI-04 | Expanded Player Passport | PlayerReviewPanel, PlayerPortfolio and Tabs | MST-03, eleven existing-style sections |
| UI-05 | Education | Existing form fields and history table | PLY-04/05, independent restricted school membership |
| UI-06 | Management/representation | Profile forms, date inputs and badges | PLY-06/07, optional verified dated links |
| UI-07 | Career/transfer history | PlayerPortfolio and TransferPlayerDialog | TRF-01/02, identity/history preserved |
| UI-08 | Transfer management | Existing tables, dialog and review status patterns | TRF-03/04, consent and authorised transitions |
| UI-09 | Referee registration | Existing person/player form components | REF-01/02, configurable verification/classification |
| UI-10 | Referee Passport | Existing profile and Tabs | REF-01/04, role-specific officiating history |
| UI-11 | Match official assignment | CreateMatchDialog and assignment controls | REF-03, configurable optional official roles |
| UI-12 | Referee statistics | Existing report cards, charts and audit table | REF-04/05, verified counts and denominators |
| UI-13 | Coach Passport | Existing profile/portfolio components | STF-02, historical appointments |
| UI-14 | Manager Passport | Existing profile and history tables | STF-03, team/player responsibilities |
| UI-15 | Stakeholder registration | Existing registration form and role selection | ACC-05/06, approval/invitation states |
| UI-16 | Fan dashboard | Existing match cards and results tables | ACC-01, published redacted data |
| UI-17 | Media dashboard | Existing report charts and download controls | ACC-02, approved media export |
| UI-18 | Scout/recruitment | Existing scout dashboard and CV request UI | ACC-03, TRF-05, authorised adult routing |
| UI-19 | Coach dashboard | ClubPerformanceReport and CoachInsightsAssistant | ACC-04, own-team approved reports |
| UI-20 | FUFA institutional dashboard | Existing KPI cards, filters and tables | ACC-07, coverage/completeness denominators |
| UI-21 | Subscription administration | Existing admin forms/tables and status badges | ACC-08, manual grant/expiry/history |
| UI-22 | Extended Match Centre | Existing fixture, formation, event and analyst views | MAT-01–04, officials/staff/provenance |

Before each interface is implemented, create its synthetic development preview, verify desktop/mobile states and obtain feedback on decisions that affect workflow. Preserve current colours, Inter typography, navigation and component patterns.

## Task record template

For each task record requirements, priority, dependencies, implementation state, actual files changed, migration numbers, automated/manual checks, permission review, acceptance evidence, remaining blockers and release decision in the changelog and test report. Do not mark database-only or preview-only work as a complete user feature.

## Deferred work and external dependencies

TRF-06/07, REF-06/07, PLY-10, ANA-07/08 and ACC-09 are deferred advanced capabilities. New ANA-05 multi-camera processing and model tuning depend on footage, calibration and validated benchmarks. Required external inputs include official rules, registrations, rights/consent/retention policies, safeguarding and QA owners, capacity/budget and pilot evaluation definitions. These inputs do not prevent implementing configurable interfaces with synthetic fixtures, but they prevent representing production configuration or integration as approved.


## Implementation evidence — 3 December 2026

Work remains in progress on `codex/academy-pilot-readiness`; nothing has been deployed or merged into production.

- B01/B02: organisation/multiple-squad setup, seasons, age categories, versioned explicit rules and entries implemented with admin UI and synthetic API/browser tests. Fixture binding, standings, formats and dashboard depth remain open.
- B03: role/grant/safeguarding tables, expiry/revocation and scope helpers, grant management API, signup ownership protection, private response cache policy, nested DOB/photo projection and private passport read audit implemented. Full legacy endpoint gates, account interfaces, invitation/role selection, consent administration, authentication recovery, private artifact protection and export/AI checks remain open.
- B04: restricted passport identity/physical fields, independent dated education history and honours implemented with UI and synthetic integration/browser tests. Full eleven-section operational integration, correction/revision UI, management/representation, verification approval and consent workflows remain open.
- B07: shared professional registration and dated team/match appointments implemented, with administration UI and synthetic backend permission/history tests. Configurable official roles, referee statistical evidence, professional passport depth, reassignment/revisions and module browser testing remain open.
- B05/B06/B08/B09/B10/B11/B12/B13 are not complete. Existing transfer history and team-specific reports remain in place; they do not establish academy pilot completion.

Migrations 24–27 are additive extensions plus explicit one-record-per-identity legacy links, rehearsed on an isolated local synthetic database. No name-based identity merging occurs. Up/down/up tests verify existing player UUID/club and historical shirt preservation. Down migrations are disposable rehearsal tooling, not a production recovery strategy.


### Subsequent onboarding alignment

B03/B09 now include administrator-controlled competition categories and registration visibility, pending professional scope requests with administrator decisions, and actual fan/journalist/coach/academy dashboards. Public/media reports use explicit approved briefs, not private team snapshots. Coach reports and AI reuse existing services with live team/report permissions. Migration 28 is required. The four advanced audience report products, full fixture/standings integration, recruitment safeguards, manual subscriptions and the remainder of the master backlog are still tracked separately.
