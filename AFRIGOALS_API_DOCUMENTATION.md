# Afrigoals API baseline and proposed extensions

Source audit 3 December 2026. Existing endpoints below are registered in source. Proposed endpoints are design contracts and are not operational implementations.

## Existing API

The main Go API uses /api/v1. middleware.AuthMiddleware protects the group after the public country/auth entry routes. Authenticated access alone does not establish the record/field permission required by the academy pilot.

| Existing family | Examples | Current behaviour and extension |
| --- | --- | --- |
| Country directory | GET /countries | Shared codes/names, reuse for new forms |
| Authentication | POST /auth/register, /auth/login, /auth/logout, /auth/refresh; GET /auth/me | Existing account/session flow, role-grant and verification corrections required |
| League | /leagues, /leagues/:id, /leagues/:league_id/clubs, /statistics | Competition identity/CRUD and aggregate counts, add seasons/configuration |
| Club/team | /clubs, /clubs/:id, /clubs/:club_id/players, /clubs/:club_id/leagues | Existing team identity and memberships, add academy parent/context |
| Player | /players, /players/:id, /players/uuid/:uuid, /players/:player_id/statistics | Existing profile and stats, add field-level policy and passport extension |
| Player career | GET /players/:id/club-history; POST /players/transfer | Existing history and immediate transfer retaining identity |
| Portfolio | /players/:id/portfolio, /career, /highlights and upload/complete routes | Existing sourced career and clip workflow to extend |
| National teams | PUT /players/:id/national-team; PUT /clubs/:club_id/call-ups/:player_id | Separate national registration/selection, preserve behaviour |
| Match/formation | /matches, /matches/:id, /matches/:match_id/summary, /formations | Fixtures, scores and squad records, add season/venue/appearance/official context |
| Analyst events | /analyst-matches/:match_id/analysis-events | Tag/edit/delete and player unassignment, retain partial-update/null behaviour |
| Analysis jobs/review | Existing video/job routes and /analyst-matches/:match_id/video-jobs/:job_id/review | Raw inference, correction versions and approved human interpretation |
| Performance | /analyst-matches/:match_id/performance-report and /players/:player_id | Shared team/player metrics with own-team filtering |
| Team reports | GET /analyst-matches/:match_id/team-reports; PUT /team-reports/:club_id; POST /team-reports/:club_id/status | Independent recipient, draft/submitted/approved/changes_requested/distributed states |
| Report review | /analyst-matches/:match_id/report-review and legacy submit/review/distribute routes | Existing match-level compatibility workflow |
| League review queue | /leagues/:league_id/report-queue and /team-reports | Current review/distribution queues |
| Scout | /scout/players, /scout/trial, /scout/ai-assistant, CV request/delivery routes | Authorised discovery and existing CV routing, extend safeguarding/filtering |
| Storage/model | Existing R2 signing/multipart, jobs and artifact proxy routes | Retain pipeline, protect academy assets and review direct model access |

Paths in this table omit the /api/v1 prefix. Some route/parameter names are historical. Consult routes/routes.go for exact verbs and ordering. Static /players/free and /matches/upcoming dispatch needs regression verification before extension.

## Proposed contracts for implementation review

| Proposed route | Purpose | Required authorisation | Requirements |
| --- | --- | --- | --- |
| /organisations and /organisations/:id/teams | Academy/club parent and existing team links | Approved organisation administration | CMP-02, DAT-01 |
| /leagues/:id/seasons | Existing competition seasons | Scoped competition administration | CMP-01 |
| /seasons/:id/categories and /rule-versions | Category and rule configuration | Scoped competition administration | CMP-01/03 |
| /seasons/:id/entries | Team entry and eligibility context | Competition approval and organisation scope | CMP-02/03 |
| /seasons/:id/standings | Derived approved results | Audience/publication projection | CMP-03, ACC-01 |
| /registration-imports/preview and /:id/commit | Bounded CSV/XLSX review/commit | Scoped registration authority and idempotency | CMP-04 |
| /players/:id/passport | Expanded existing player identity/profile | Row plus field/purpose policy | PLY-01–09 |
| /players/:id/registrations and /movements | Effective-dated membership/history | Relevant organisation and approval authority | TRF-01/02, DAT-03 |
| /players/:id/enrolments | Independent restricted education | Authorised education/safeguarding scope | PLY-04/05 |
| /players/:id/relationships | Staff/guardian/representation links | Verified relationship and restricted purpose | PLY-06/07 |
| /referees and /referees/:id/passport | Person-linked referee profiles/history | Registration authority or permitted professional view | REF-01/02 |
| /official-roles | Configurable appointment catalogue | Authorised configuration | REF-03 |
| /matches/:id/appointments and /appearances | Historical participants and officials | Scoped match management | MAT-02/03, REF-03 |
| /matches/:id/verification | Review and publish an immutable revision | Assigned QA/reviewer approval | MAT-04, ANA-03 |
| /matches/:id/reports/:audience | Shared fan/media/scout/coach projection | Audience, record, publication and entitlement checks | ACC-01–04 |
| /assets/:id/download | Protected media/document download | Recheck current record/rights/consent access | ANA-04, SEC-02/03 |
| /role-grants and /invitations | Scoped approved multi-role access | Authorised grant issuer, audited | ACC-05/06 |
| /subscriptions and /entitlements | Manual commercial access lifecycle | Approved commercial administrator | ACC-08 |
| /institutional/pilot-reports | Aggregate FUFA evaluation | Scoped institutional grant | ACC-07 |

Preserve current response contracts for existing callers. New endpoints should return a consistent success/data envelope and a structured error with a stable code, message and validation fields. Validation errors must avoid exposing confidential identity/organisation data to an unauthorised caller.

## Required endpoint behaviours

- Authenticate, resolve live approved grants, check organisation/record scope, then apply field/publication policy. Enforce commercial entitlements after those checks.
- Use allowlisted patch fields and reject mismatched path/body recipient IDs. Support explicit null where clearing a relationship is permitted, and distinguish it from an omitted field.
- Return 401 for unauthenticated, 403 for denied scope, 404 for a safely undisclosed/missing record, 409 for stale/conflicting state and validation errors for invalid data. Match existing conventions where compatibility requires it.
- Return empty/unavailable data explicitly. A missing statistic does not become a measured zero. Include evidence/revision/source metadata for verified reports.
- Lock transitions and require idempotency for imports/movements. Reject stale review versions and invalid state changes without partial writes.
- Apply identical row/field restrictions to nested JSON, PDF/CSV/image exports, saved AI answers and artifact URLs. Sensitive responses must avoid shared caching.
- Bound pagination, file sizes, query ranges and import rows. Treat external download URLs as untrusted input and use the existing validated source-download path.
- Upload completion must verify object existence/size/type and record rights before allowing publication. Avoid exposing private storage credentials or permanent public links.

## Compatibility and acceptance

Keep existing analyst tagging, national selection, formation availability, transfer identity and recipient-specific team report behaviour. New academy context should be optional for old records and validated for new academy fixtures. Each new route needs synthetic allow/deny tests for the role/organisation/record/field combinations in the access matrix.

No federation, camera, payment or AI accuracy integration is represented as operational until tested with the authorised external system and documented acceptance evidence.


## Implemented academy module routes (database migrations 24–27 required)

All paths below are relative to `/api/v1` and require authentication. These are implemented routes, while the other future contracts in this document remain proposed unless separately noted.

| Method/path | Current permission and function |
| --- | --- |
| GET/POST /organisations | List root or explicitly granted organisations; creation root only |
| GET/POST /organisations/:organisation_id/teams | Root or scoped academy/club administrator; multiple squads |
| PUT /organisations/:organisation_id/teams/:club_id | Root-only link of existing squad, refuses moving to a different parent |
| GET/POST /leagues/:league_id/seasons | League ownership or root |
| GET /seasons/:season_id/configuration | League ownership or root; categories/rules/entries |
| POST /seasons/:season_id/categories, /rules, /entries | League ownership or root; explicit versioned configuration |
| GET /users/:user_id/role-grants | Own grants or root |
| POST /role-grants; DELETE /role-grants/:grant_id | Root, validated scope/dates and atomic audit; legacy primary ownership needs reassignment |
| GET/PUT /players/:player_id/private-passport | Private-player authority for read; management authority for write |
| POST /players/:player_id/education, /honours | Player management authority, validation and audit |
| GET/POST /professionals | Root professional registration |
| GET/POST /clubs/:club_id/staff-appointments | Scoped team read/management respectively |
| GET/POST /matches/:match_id/appointments | Assigned analysis or own-team read; official writes league/root, staff writes own-team management plus dated staff relationship |
| POST /clubs/:club_id/player-import | Team management, CSV/XLSX preview and atomic confirmed import; 500 rows/2 MB, duplicate revalidation and evidence source |

Missing tables/columns in these modules return HTTP 503 with a migration-required message instead of falsely reporting a save failure. `go run ./cmd/schema-status` provides credential-safe read-only diagnosis. Professional role configuration, complete consent/verification administration, imports of organisation records and specialist audiences remain unfinished.


## Controlled onboarding and dashboards — migration 28

- Public GET `/registration/catalog`: only admin-opened competition names, category and country; no operational associations.
- Public GET `/registration/competitions/:league_id/teams`: existing non-external teams appropriate to the competition category plus registered academies.
- Public POST `/auth/register`: fan/media/scout standard account or a pending professional request using `league_id`, `competition_type` and `club_id`/`organisation_id` as appropriate. Free-text league/club ownership is not accepted. Professional signup does not assign a management scope.
- Root GET/POST `/admin/competition-catalog`, PUT `/admin/competition-catalog/:league_id`: create/classify competitions and control registration visibility.
- GET `/my/access-requests`: own requests only. Root GET `/admin/access-requests`; POST `/admin/access-requests/:request_id/review` with `decision` approved/rejected and `notes`. Already reviewed requests return 409. Approval validates current catalogue membership, creates a scoped grant and updates the account in one transaction.
- GET `/dashboards/fan`: explicitly published results/public summaries. GET `/dashboards/media`: journalist/root projection including approved media notes. GET `/media/matches/:match_id/brief`: audited plain-text journalist download. No private snapshot, DOB, education or guardian associations are projected.
- GET `/dashboards/coach`: live assigned teams and distributed own-team reports. Existing scoped performance and AI endpoints serve the detailed report.
- PUT `/matches/:match_id/publication`: root/own competition manager explicitly publishes headline/summary/media notes or withdraws a publication. Result and review approval are prerequisites.

All paths are relative to `/api/v1`. New audience accounts are denied legacy operational API families, even when a direct URL is supplied. Middleware navigation is a convenience; API authorisation remains authoritative.


## Catalogue-based professional registration (football and futsal)

This supersedes free-text league_name / club_name ownership creation at POST /api/v1/auth/register. Existing accounts are unchanged.

- GET /api/v1/registration/competitions?discipline=futsal is public and returns signup-enabled competitions, category, playing discipline, format and game settings.
- GET /api/v1/registration/competitions/:league_id/teams is public and returns teams registered in that competition with its matching discipline.
- POST /api/v1/auth/register accepts full_name, email, password, role, discipline, competition_type, league_id and (for club_manager / coach) club_id. A professional request creates a fan account plus requested_role and a pending access request; it does not grant the requested professional authority immediately.
- GET /api/v1/league/access-requests and POST /api/v1/league/access-requests/:request_id/review allow an assigned league manager to review club-manager, coach and analyst requests within that league. A league manager cannot approve league-manager authority. Platform administrators retain /admin/access-requests.
- Login and current-user responses include dashboard_scope (discipline, competition_name, team_name and approved assignment IDs). These are derived from stored assignments, not client preferences.
- Creating a club as a league manager joins it to that manager's own league if no league_ids are supplied; an explicit foreign league is forbidden. Club and competition disciplines must match, and club creation / membership commit atomically.

Synthetic test data is documented in docs/futsal-demo-guide.md. All demo names and match publications are labelled Demo; normal account approval still applies to new public signups.
