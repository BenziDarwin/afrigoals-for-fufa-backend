# Afrigoals development audit

Audit date 3 December 2026. Target production readiness 1 January 2027.

## Scope and sources

The primary functional source is Afrigoals_Academy_League_Development_Requirements.pdf, version 1.0, dated 3 December 2026, twelve pages. The master development instruction supplied in this chat supplements its field, role, safeguarding, preview, testing and documentation requirements.

This audit describes the inspected local source. It does not establish the current deployed schema, a binding FUFA agreement, measured event accuracy or production readiness. The PDF describes proposed requirements and requires official competition data and scope confirmation. All 63 PDF requirement IDs are retained below. Additional master obligations have MST identifiers.

## Repository baseline

| Repository | Architecture | Starting working tree |
| --- | --- | --- |
| Afrigoals-API | Go 1.24.3, Fiber 2.52.9, GORM/PostgreSQL, SQL migrations 1–23, R2 storage and model proxy | Clean on main at 75596bb before creating codex/academy-pilot-readiness |
| Afrigoals-Website-Nextjs | Next.js 13.5.1 App Router, React 18.2, TypeScript 5.2.2, Tailwind, Radix, Recharts, jsPDF and Axios | Existing untracked .claude/ preserved |
| Afrigoals-AI-Agent | FastAPI/Pydantic, configurable detection/tracking pipeline, Modal and persisted review artifacts | Existing user edits and untracked review files preserved |

The AI working copy contains user changes and is not represented as an independently released baseline. No production database connection, academy data import or deployment is part of Phase 0.

## Existing implementation inventory

| Area | Evidence and finding |
| --- | --- |
| Frontend | app/, components/dashboard/layout.tsx, components/dashboard/data-page.tsx, core/service.ts and core/baseURL.ts provide shared navigation, CRUD and API patterns. |
| Design system | app/global.css, app/mockups.css, Inter in app/layout.tsx, components/ui/, AppShell, DashboardLayout, CountrySelect and current dialogs are reusable. |
| API | routes/routes.go registers v1 leagues, clubs, players, matches, formations, analyst events/jobs/reports and scout workflows. Country/auth entry routes precede authentication. |
| Core schema | League supplies competition identity. Club supplies the team identity used by matches and players. club_leagues supplies membership. Academy parent, season and registration-period models are absent. |
| Authentication | middleware/jwt.go validates tokens and loads the current User from the database. models/user.go has five single-role values. Ownership helpers protect some operations. Frontend role cookies control navigation. |
| Player Passport | Existing player review/profile panels, PlayerPortfolio, player_profile_analysis.go, player_portfolio.go, career records and highlights provide a substantial reusable base. |
| Transfers | TransferPlayer locks and updates the existing player. Migration 20 records club changes through a trigger. Career entries have dates, but are not authoritative effective-dated registrations. |
| National teams | Migrations 19–21, national call-ups, roster projection and formation availability distinguish primary club and national team. Academy changes must retain those relationships. |
| Analysis | Existing upload/multipart, model job proxy, playback, tagging, correction/unassignment, clips, raw results and versioned review documents implement the analyst workflow. |
| AI and cameras | FastAPI/Modal accepts footage sources and produces tracking artifacts. Track IDs remain inference-local. Academy accuracy and multi-camera synchronisation are unverified. |
| AI Coach Insights | services/ai_assistant.go and CoachInsightsAssistant reuse shared performance data. Team scopes and measured/estimated/unavailable labels must be preserved. |
| Reports | performance_* services, player reports, recipient-specific team snapshots, review/distribution queues and PDF/chart components exist. Four approved stakeholder products are incomplete. |
| Administration | Existing admin, league, club, analyst and scout dashboards are reusable. Academy-parent, fan, journalist, FUFA and professional/guardian scopes need extension. |
| Deployment | README documents Go/Postgres/ffmpeg/migrations and R2/model settings. main.go listens on 6767. Earlier session supplied a Contabo systemd service, but current remote state is unverified. Next rewrites and Modal deployment configuration exist. |
| Tests | Go service/route tests, 46 frontend Node regressions and Playwright suites exist. Several DB integrations select existing records and are opt-in. Current results belong in AFRIGOALS_TEST_REPORT.md. |

## Corrections required before academy onboarding

| Finding | Source evidence | Required correction | Requirement |
| --- | --- | --- | --- |
| F-01 Organisational privilege claims | RegisterUser accepts league/club-manager registration against existing names. An existing club-manager check does not establish the applicant's authority. | Invitations or approved scoped grants for existing organisations and reviewed analyst assignment. | SEC-01, ACC-05 |
| F-02 Exact DOB disclosure | Ordinary profile/list and nested Player responses return exact DOB without a shared field policy. | Restricted DTOs, appropriate age/category projections and publication/consent checks. | SEC-02, PLY-01 |
| F-03 Media access paths | main.go mounts /uploads before authentication. R2 configuration supports public URLs. next.config.js proxies /models-api directly. | Private academy objects, authorised downloads, model-route review and rights records. | SEC-01, SEC-03, ANA-04 |
| F-04 Route specificity | /players/free and /matches/upcoming follow overlapping one-segment parameter routes. | Reproduce HTTP dispatch and order static routes before overlapping parameters. | CMP-03, ANA-01 |
| F-05 Verification/recovery stubs | VerifyEmail accepts any nonempty token. ResetPasswordRequest does not create/deliver/consume reset tokens. | Complete token lifecycle and accurate user-facing verification states. | SEC-01 |
| F-06 Access and response cache | Some reads are authenticated but broadly scoped. A shared 30-second GET cache is attached to user/league/match reads. | Check every route and nested response, remove sensitive shared caching or enforce safe keys. | SEC-01, SEC-02 |
| F-07 Historical affiliations | projectMatchSquad derives some report team associations from current ClubID/NationalTeamID. | Prefer match participant snapshots and dated registrations for historical reports. | DAT-03, MAT-02, TRF-02 |
| F-08 Demo/commercial surfaces | Public /matches uses mock-api. Subscription cards contain static prices/features. Scout question limits cover only an AI allowance. | Approved shared-data projections and genuine server-side entitlements. | ACC-01, ACC-08 |

These are source findings. HTTP reproduction, deployed configuration and end-to-end acceptance evidence are tracked separately. Test passage alone does not close these findings.

## Requirement gap matrix

Priority in this matrix is the PDF source priority. The master explicitly expands some passport and account infrastructure into P0. Those differences are recorded in the implementation plan. Existing functionality still needs Academy pilot acceptance evidence.

| Requirement | Status | Existing functionality | Missing functionality | Required modification | Priority | Dependencies |
| --- | --- | --- | --- | --- | --- | --- |
| CMP-01 Competition, season and age categories | Partially implemented | League CRUD and countries | Seasons, categories and configurable rules | Extend League with season/category/rule records | P0 | DAT-01, SEC-01 |
| CMP-02 Academy, club and teams | Partially implemented | Club team identities and club_leagues | Parent academy, multiple squads, logo and approved contacts | Parent organisation for existing team records | P0 | CMP-01, DAT-01, SEC-02 |
| CMP-03 Fixtures, results, rules and standings | Requires correction | Match fixtures/results and formations | Rules, result approval and genuine standings; public mock reads | Version rules, approve results, derive standings and replace relevant mocks | P0 | CMP-01, MAT-01, MAT-04 |
| CMP-04 Bulk registration | Missing | Individual player/squad forms | CSV/XLSX validation, duplicate resolution and safe retries | Preview and transactional import using existing creation logic | P0 | CMP-02, PLY-01, SEC-02 |
| CMP-05 Historical seasons and formats | Partially implemented | Dated historical matches | Seasons, groups and knockout stages | Configurable confirmed competition format | P1 | CMP-01, CMP-03 |
| CMP-06 Academy dashboard | Partially implemented | Club dashboard and DataPage | Cross-squad staff/registration overview | Extend existing dashboard filters and tables | P1 | CMP-02, PLY-02, STF-01 |
| PLY-01 Identity and verification | Partially implemented | Player ID/UUID, name, DOB, nationality and photo | Federation ID, gender, verification/source and safe visibility | Preserve identity and add restricted identity fields | P0 | DAT-01, DAT-02, SEC-02 |
| PLY-02 Football registrations | Partially implemented | Primary/national team, position, shirts and call-ups | Concurrent dated registrations, category, status and secondary position | Registration records with compatible current-club projection | P0 | CMP-01, DAT-03, PLY-01 |
| PLY-03 Physical attributes and eligibility | Missing | Position and nationality | Preferred foot, dated height/weight, district/eligibility | Optional sourced attributes with field permissions | P1 | PLY-01, SEC-02 |
| PLY-04 School membership | Missing | No school/enrolment model found | School, school team and separate membership | Restricted independent school enrolments | P0 | DAT-01, DAT-03, SEC-02 |
| PLY-05 Educational history | Missing | No structured education profile found | Level, history, scholarship and school competition | Purpose-limited dated education records | P1 | PLY-04, SEC-02 |
| PLY-06 Managers, coaches and guardian | Missing | User points to one Club or League | Person-based appointments and verified guardian links | Dated staff/guardian relationships | P0 | DAT-01, SEC-01, SEC-02 |
| PLY-07 Development coach and representative | Missing | No representative/licence model found | Optional representative, licence, verification and period | Dated optional representation and licence records | P1 | PLY-06, SEC-02 |
| PLY-08 Participation and career history | Partially implemented | Player-linked events, career entries and club history | Verified appearances/minutes and historical affiliation | Appearance records and as-of-match reporting | P0 | MAT-02, DAT-03, TRF-02 |
| PLY-09 Portfolio, honours and development | Partially implemented | Career portfolio, highlights and evidence | Honours, comparisons and validated trends | Extend portfolio and approval/source controls | P1 | PLY-08, ANA-03, SEC-04 |
| PLY-10 Sensitive medical/support detail | Deferred | No dedicated schema found | Justified purpose and restricted access | Defer detailed collection until authorised | P2 | SEC-02, SEC-04 |
| TRF-01 Transfers and age promotion | Partially implemented | Locked transfer preserves player ID | Effective academy/category/senior movements | Add dated movements and distinguish promotion | P0 | CMP-02, PLY-02, DAT-03 |
| TRF-02 Registration/transfer history | Partially implemented | Trigger records clubs, shirts and timestamp | Effective registration period, source and approval state | Preserve trigger history and add authoritative registrations | P0 | TRF-01, DAT-03 |
| TRF-03 Transfer request workflow | Missing | Immediate authorised transfer operation | Receiving/current-organisation review and consent | Locked transfer state machine, separate official approval | P1 | TRF-02, SEC-02, SEC-03 |
| TRF-04 Loans and downloadable history | Missing | Permitted readers can view club history | Loan parent club, dates and scoped download | Loan relationships and authorised exports | P1 | TRF-03, SEC-05 |
| TRF-05 Recruitment and shortlists | Partially implemented | Scout CV request/response/delivery | Shortlist and adult intermediary policy for minors | Extend existing CV workflow with verified authority | P1 | ACC-03, SEC-02 |
| TRF-06 Recruitment centre/windows | Deferred | Scout discovery and position filters | Window-aware comparative recruitment | Defer advanced recruitment workflows | P2 | TRF-03, TRF-05 |
| TRF-07 Official/commercial integration | Deferred | No official interface found | Agreed federation and transaction interfaces | Document interfaces only after external agreement | P3 | SEC-04 |
| REF-01 Referee identity | Missing | CV can classify a referee track | Person/profile ID, federation reference and verification | Referee profile linked to shared Person | P0 | DAT-01, DAT-02 |
| REF-02 Qualifications and status | Missing | No referee qualification catalogue | Classification, specialisation and certification | Configurable dated qualification records | P0 | REF-01 |
| REF-03 Match official assignment | Missing | Match teams, formations and analysts | Dated appointments for configured official roles | Extend match creation and appointment snapshots | P0 | REF-01, MAT-01, DAT-03 |
| REF-04 Verified officiating statistics | Missing | Disciplinary event types exist | Decision/communicating official and verified attribution | Event-official links and role-specific denominators | P0 | REF-03, ANA-03 |
| REF-05 Decisions and professional history | Missing | Second-based events and clip links | Referee-attributed fouls/offsides and qualifications | Reviewable participant attribution and career records | P1 | REF-04, MAT-04 |
| REF-06 Availability and development | Deferred | No referee calendar found | Availability, training and restricted fitness | Defer advanced calendar/fitness collection | P2 | REF-01, SEC-02 |
| REF-07 Assessments | Deferred | No registered assessor/assessment records | Appointed assessor and evidence-backed restricted findings | Defer advanced assessment; role scope must support it | P2 | REF-03, SEC-01 |
| STF-01 Staff identity and appointments | Missing | User name and club/league pointers | Shared person, professional roles and dated appointments | Person-linked staff and team relationships | P0 | DAT-01, CMP-02 |
| STF-02 Coach Passport | Missing | Existing reports and AI insights are reusable | Qualifications and verified coaching history | Extend existing profile components | P1 | STF-01, MAT-03 |
| STF-03 Manager Passport | Missing | Club-manager account | Responsibilities, player links and historical appointments | Person profile with dated management scope | P1 | STF-01, PLY-06 |
| MAT-01 Fixture traceability | Partially implemented | Match ID/UUID, league, teams, date and scores | Season, category, venue and verified result | Nullable legacy context and validated academy context | P0 | CMP-01, CMP-03 |
| MAT-02 Historical participation | Partially implemented | Lineup/substitute snapshots include shirts and player IDs | Appearances, intervals and verified minutes | Dated appearance records and preserved match affiliations | P0 | DAT-03, CMP-03 |
| MAT-03 Match staff and officials | Missing | Analysts are recorded | Coaches, managers and officials as of match date | Dated appointments plus match snapshots | P0 | STF-01, REF-03 |
| MAT-04 Provenance and verification | Partially implemented | Analysts, video sources, review revisions and team reviews | Unified reviewer/QA source and approved match revision | Link current jobs/events/reviews to verified release | P0 | ANA-03, SEC-03 |
| MAT-05 Commissioners and assessors | Missing | No official-role catalogue | Optional appointments and restricted assessments | Reuse configurable official appointments | P1 | REF-03, SEC-01 |
| ANA-01 Preserve analysis workflow | Already implemented | Upload, playback, tags, corrections, clipping and unassignment | Academy fixture regression evidence after extension | Reuse existing workspace/jobs/events | P0 | CMP-01, MAT-01 |
| ANA-02 Core events and unavailable data | Partially implemented | Event catalogue, attribution and measured/estimated/unavailable metrics | Agreed taxonomy and independently reviewed accuracy | Reuse catalogue and validate evidence/definitions | P0 | MAT-04 |
| ANA-03 Human verification/publication | Partially implemented | Track/event corrections, immutable revisions and team approval | QA scope and explicit verified-event release | Extend current review states and release snapshots | P0 | ACC-05, MAT-04 |
| ANA-04 Secure camera-independent ingestion | Requires correction | R2/multipart, ffmpeg, model jobs and source downloads | Private sensitive media, rights and acceptance evidence | Keep ingestion and protect academy artifacts | P0 | SEC-02, SEC-03, SEC-04 |
| ANA-05 Two-camera synchronisation | Deferred | Multiple match videos and single-source jobs | Synchronisation/calibration and overlap evidence | Add after footage and scope confirmation | P1 | ANA-04 |
| ANA-06 Detection/tracking improvement | Partially implemented | Existing models and human review aids | Measured academy errors and validated improvements | Benchmark rights-cleared footage before tuning | P1 | ANA-01, MAT-04 |
| ANA-07 Advanced spatial/physical analysis | Deferred | Existing physical/spatial outputs and review aids | Validated coverage, cross-camera identity and jersey accuracy | Preserve supported outputs and defer new advanced claims | P2 | ANA-05, ANA-06 |
| ANA-08 Predictive/live automation | Deferred | Labelled scoring heuristic and experimental streaming | Validated xG/xA/live operational evidence | Defer new predictive/live capabilities | P3 | ANA-02, ANA-06 |
| ACC-01 Fan account/report | Missing | Marketing/public pages, partly mock-backed | Fan role and approved redacted summaries | Audience projection over shared verified data | P0 | SEC-01, SEC-02, CMP-03, MAT-04 |
| ACC-02 Media account/report | Missing | Report charts and PDF generators | Journalist role and approved audience export | Media template using shared report services | P0 | ACC-05, MAT-04, SEC-05 |
| ACC-03 Scout account/report | Partially implemented | Scout role/search/AI/CV workflows | Academy/category filters, appearances and safeguards | Extend current scout API and passport policy | P0 | PLY-02, PLY-08, SEC-02 |
| ACC-04 Coach account/report | Partially implemented | Club-manager team/player reports and AI insights | Independent coach role, appointments and publication | Coach grants reusing team reports and assistant | P0 | STF-01, SEC-01, ANA-03 |
| ACC-05 Management, analyst, QA/admin | Requires correction | Five roles, JWT and some ownership helpers | Multiple approved scoped roles and QA | Separate grants from plans and close unsafe claims | P0 | DAT-01, SEC-01 |
| ACC-06 Self/guardian/professional access | Missing | These roles are absent | Self/ward/appointment scopes and verified adults | P0 role infrastructure, later specialist dashboard depth | P1 | ACC-05, SEC-02, PLY-06 |
| ACC-07 FUFA evaluation dashboard | Missing | League totals and analysis completeness | Coverage, usage/downloads and monthly evaluation | Institutional aggregates with defined denominators | P1 | MAT-04, ACC-05, SEC-03 |
| ACC-08 Subscriptions and entitlements | Partially implemented | Static plans and server scout AI trial allowance | Packages, dates, manual activation, institutional grants | Backend entitlements after record authorisation | P1 | ACC-05, SEC-01 |
| ACC-09 Payments and renewals | Deferred | No football subscription payment lifecycle | Confirmed provider/commercial requirements | Defer payments, retain manual access in ACC-08 | P2 | ACC-08, SEC-04 |
| DAT-01 Shared Person and role profiles | Missing | Separate permanent User and Player identities | Shared person link across professional roles | Nullable links and verified identity linking | P0 | Identity-linking policy |
| DAT-02 Permanent identifiers | Partially implemented | Player/team/league/match/user keys and UUIDs | New profile/organisation/movement IDs and display codes | Keep current IDs, add immutable new identifiers | P0 | DAT-01 |
| DAT-03 Effective-dated relationships | Partially implemented | Career dates, transfer trigger and lineup snapshots | Authoritative registrations, enrolments and appointments | Dated relationships and as-of-match projections | P0 | CMP-02, PLY-02, STF-01 |
| SEC-01 Authentication/authorisation | Requires correction | JWT, live DB user loading and ownership helpers | Approved role grants and uniform record/field policies | Route/export audit and completed auth verification | P0 | DAT-01, ACC-05 |
| SEC-02 Minor safeguarding | Missing | Basic external-player visibility and recipient CV grants | Consent, verified guardians, DOB/school/photo restrictions | Shared restricted projections and adult enquiry routing | P0 | DAT-01, SEC-01 |
| SEC-03 Storage, audit and recovery | Requires correction | Migrations and immutable video-review revisions | Private academy media, broad sensitive audit and demonstrated restore | Protected downloads, revision audit and isolated rehearsal | P0 | SEC-01, ANA-04 |
| SEC-04 Rights and retention | Missing | No structured rights/retention register found | Purpose, ownership, permission and deletion policies | Rights records with responsible-owner confirmation | P0 | External policy confirmation |
| SEC-05 Exports and access review | Missing | Some team/player report ownership controls | Export audit, revocation review and consistent field scope | Shared policy and audited protected downloads | P1 | SEC-01, SEC-03 |

## Additional master obligations

| ID | Status | Obligation | Required work | Priority |
| --- | --- | --- | --- | --- |
| MST-01 | Already implemented | Preserve existing stack and analyst entry points | Academy regression checks and compatible extensions | P0 |
| MST-02 | Already implemented | Audit and prioritised backlog | This documentation change, then approved implementation tranches | P0 |
| MST-03 | Partially implemented | Eleven passport sections | Extend existing profile/portfolio with full tab set | P0 |
| MST-04 | Missing | Full education fields | Institution, region, level, school team, scholarships and dated history | P0 |
| MST-05 | Missing | Optional management/representation | Dated staff, verified guardians, optional agents/licences and history | P0 |
| MST-06 | Missing | All stakeholder role types and multiple roles | Scoped grants for every master-listed role, legacy compatibility | P0 |
| MST-07 | Missing | Configurable match official/staff roles | Include optional commissioner/assessor without requiring every role | P0 |
| MST-08 | Missing | Four reports from one verified match | Fan/media/scout/coach projections over one revision | P0 |
| MST-09 | Missing | Uniform sensitive field protection | Cover nested JSON, AI context, exports and footage | P0 |
| MST-10 | Missing | Twenty-two interface previews | Follow preview register before implementing each new interface | P0 |
| MST-11 | Partially implemented | Migration and recovery procedures | Isolated restore rehearsal and recorded record-count checks | P0 |
| MST-12 | Already implemented | Shared countries directory | Reuse CountrySelect and country codes for new records | P0 |
| MST-13 | Missing | Four-month evaluation evidence | Operational, usage, satisfaction and cost measurements | P1 |
| MST-14 | Missing | Configurable manual commercial access | Individual/institutional packages, expiry and history | P1 |
| MST-15 | Already implemented | Call-ups, availability and event unassignment | Preserve their regression coverage | P0 |
| MST-16 | Requires correction | Synthetic/anonymised testing | Disposable synthetic DB rather than tests selecting live people | P0 |
| MST-17 | Already implemented | Reviewable branch and release controls | Scoped commits, reviewed migrations and explicit production approval | P0 |

The first structural tranche is Academy competition/organisation foundations plus the expanded Player Passport, including their privacy and history dependencies. See [the implementation plan](AFRIGOALS_IMPLEMENTATION_PLAN.md) for ordering, acceptance criteria and preview coverage.
