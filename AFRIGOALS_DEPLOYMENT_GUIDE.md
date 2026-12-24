# Afrigoals deployment and recovery guide

Planning baseline 3 December 2026. No production release is authorised by this guide. Master section 21 requires explicit approval for production deployment and merging into the production branch.

## Current architecture and configuration

The Next.js frontend calls the Go API through its existing rewrite. The Go API owns PostgreSQL data and brokers R2 uploads and FastAPI/Modal jobs. Continue using these services and repositories. main.go currently listens on 6767. Earlier session evidence identifies afrigoals-api.service with working directory /root/afrigoals-for-fufa-backend and executable /usr/local/bin/Afrigoals-API. Reconfirm those paths/service settings before a future approved deployment.

Use the existing environment/secret system. Required groups include database connection, JWT/admin bootstrap, R2 signing/storage and model upload/status/result/artifact URLs. Frontend API_BASE_URL and model rewrite settings must match the intended environment. Never put real values, access tokens or child data into these documents, commits, test output or screenshots. Keep AUTO_MIGRATE disabled on deployed databases.

## Git and staging preparation

1. Inspect every working tree and preserve unrelated edits. The Phase 0 API branch is codex/academy-pilot-readiness. The AI working copy contains existing user changes.
2. Confirm source requirements, actual migration version and schema drift using read-only inspection. Repository migration files now extend through 27. Migrations 24–27 implement academy configuration, scoped access, restricted passports and professional appointments. Check the actual database version before applying them.
3. Use small module commits and reviewed UI previews. Merge only after required checks and explicit approval for the production branch.
4. Provision an isolated PostgreSQL staging database and private media namespace using synthetic/anonymised identities. Do not clone unrestricted child PII into development.
5. Record confirmed official rules and permissions as environment-specific configuration. Missing external authority stays unverified.

## Baseline verification commands

In the API repository run Go tests and build through the normal entry point. On Windows keep temporary/cache files inside the ignored .cache directory. Do not set integration DSNs to production.

```powershell
$env:GOTMPDIR = Join-Path (Get-Location) '.cache/go-tmp'
$env:GOCACHE = Join-Path (Get-Location) '.cache/go-build-cache'
go test ./...
go build -o .cache/Afrigoals-API.exe .
```

In the frontend use the repository scripts or their direct Node equivalents when npm is unavailable.

```powershell
node --test tests/*.test.cjs
node node_modules/typescript/bin/tsc --noEmit --incremental false
node node_modules/next/dist/bin/next lint
$env:NEXT_TELEMETRY_DISABLED = '1'
node node_modules/next/dist/bin/next build
```

The build skips lint through current Next configuration. Record lint separately. The existing Playwright configuration builds and starts a test server using npm/npx. Run the e2e suites in a prepared environment with dependencies/browser installed and synthetic API fixtures. A missing browser or GPU is an unverified dependency, not a test pass.

## Migration and restore rehearsal

Configure protected PostgreSQL service credentials outside the repository. The following examples use a preconfigured staging service and a disposable restore database. Replace names only after verifying they point to staging. Commands must never print credentials.

```bash
export PGSERVICE=afrigoals_staging
pg_dump --format=custom --file=afrigoals-before-migration.dump
pg_restore --list afrigoals-before-migration.dump
```

1. Restore the backup into a separate empty rehearsal database with controlled access. Avoid destructive restore flags against a populated database.
2. Record row counts, permanent keys/UUIDs, registration histories and selected historical team/shirt/report snapshots.
3. Apply new migrations using the existing golang-migrate process and protected staging DATABASE_URL.
4. Test legacy competitions plus the synthetic academy import/passport/transfer/referee/match/report path and permission deny cases.
5. Test migration down/up only on disposable synthetic data. Never execute a destructive down migration against production.
6. Rehearse restoration into a fresh database, compare evidence and document restore duration, integrity checks, storage encryption and who can access backup files.

Use expand/backfill/validate changes. Do not rewrite applied migrations, force a dirty migration version without diagnosing the cause, or replace current IDs to fit a new model. A database backup without a successful restore rehearsal is incomplete recovery evidence.

## Production readiness and approval

Before requesting release approval, provide the reviewed commits, migration/compatibility evidence, module acceptance results, safeguarding/rights decisions, backup/restore record, remaining issues, operating owner and rollback approach. Obtain explicit deployment and production-merge approval. Do not represent the proposed January target as achieved before these checks.

For an approved release, confirm the real systemd/nginx/API/Modal/frontend settings, produce a recoverable backup, build a versioned binary, install the approved binary using the existing service arrangement, apply reviewed compatible migrations and deploy the frontend configuration that matches the API. Release the database/API before a frontend that requires new endpoints, while retaining old caller support. Avoid exposing new academy intake until safeguarding and data-history gates pass.

## Post-release checks

- Login/logout and live role/organisation grants.
- Existing senior fixture, national call-up, formation availability and analyst tagging/unassignment.
- Academy multi-team registration and restricted passport fields.
- Historic affiliation after transfer and correct match-specific shirts/staff/officials.
- QA review/publication and four audience reports from the same approved revision.
- Own-team report isolation, subscription expiry if included and protected media/model/download paths.
- Error rates, response latency, job status and documented pilot coverage/report turnaround measurements.

## Recovery and rollback

Keep the prior application binary/configuration and identify its compatibility with expanded schema. Prefer rolling back the application while retaining new records, then apply a reviewed forward schema/data repair. Stop intake if continued writes would corrupt identity/history. Restore a database only under the approved incident procedure after assessing writes since the backup and the agreed recovery objectives.

Never erase new registrations, official appointments, consent records or analysis to make an old binary start. Retain audit and recovery evidence and notify the designated operational owner through the agreed incident process. Recovery-time and recovery-point objectives, backup retention and responsible owners remain to be agreed.


## Diagnosing a missing academy table

`relation "organisations" does not exist` means the API binary is newer than the database schema. Slow-query warnings are a separate latency observation. Restarting the frontend or enabling AutoMigrate does not establish the required versioned schema.

Run the credential-safe, read-only inspection command from the API repository:

```powershell
go run ./cmd/schema-status
```

It loads `.env` using the same dotenv precedence as the API and prints migration version/dirty status, whether the target is loopback, and missing academy tables. It never prints the URL or account credentials and sets the connection read-only. The command requires DATABASE_URL.

The configured remote database was inspected read-only on 3 December 2026: version 23, dirty=false; academy tables from 24–27 were absent. No remote schema changes were made during diagnosis. A remote target may also serve production even when the browser uses localhost. Confirm approval for that target before applying schema changes.

For the reviewed upgrade, load DATABASE_URL securely into the shell, verify the version is still 23 and clean, and apply only the four pending migrations:

```powershell
migrate -path ./migrations -database $env:DATABASE_URL version
migrate -path ./migrations -database $env:DATABASE_URL up 4
go run ./cmd/schema-status
```

Do not use `force`, `down`, or recreate the database to fix a missing table. If migration tracking differs from schema reality or is dirty, stop and diagnose that state. Follow the backup/recovery and approval procedures above. After a successful upgrade the existing API process can see the new tables; restart the API to load the improved 503 setup-error handling if its binary predates that code.


## Registration/dashboard upgrade and academy setup

Current repository head is migration 28. If migrations 24–27 are already applied cleanly, migration 28 is one additional upgrade. If the target is still at 23, five migrations are pending. Confirm the target and approval before changing a remote/live database; run `go run ./cmd/schema-status` first. Do not re-run already applied SQL manually or force migration tracking.

After the approved upgrade, restart the API with the matching code and use the local application:

1. Admin → Competition catalogue: create/configure the competition category (Academy, Club or International), choose its directory country and explicitly open account registration.
2. Admin → Academies: for an academy, register an organisation of type Academy and add its squads. Select the competition, create the season/age categories, enter confirmed rules and register each squad.
3. On Register, choose Academy Administrator, Team/Club Manager, League Manager, Coach or Analyst and select the matching existing competition and organisation/team. These applicants start with fan access pending approval.
4. Admin → Access requests: verify the person’s authority and approve/reject with notes. The applicant refreshes account access to reach the correct dashboard.
5. Fan and Journalist dashboards show only administrator-published briefs. Admin → Published match briefs creates/withdraws explicit public/media content after result/report approval. Coach dashboards show distributed own-team performance and link to existing coaching insights.

Paths: `/dashboard/admin/competition-catalog`, `/dashboard/admin/academies`, `/dashboard/admin/access-requests`, `/dashboard/admin/publications`, `/dashboard/fan`, `/dashboard/journalist`, `/dashboard/coach`, `/dashboard/academy`.
