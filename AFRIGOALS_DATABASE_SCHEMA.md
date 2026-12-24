# Afrigoals database schema and extension design

Inspected source baseline 3 December 2026. This document separates the existing migration-defined schema from proposed extensions. No academy schema migration has been created or executed during Phase 0.

## Existing schema and relationships

Repository migrations currently end at 000023_team_match_reports. A deployed database's actual version and drift must be checked before assigning new migration numbers. Historical session evidence is not a current schema inspection.

| Existing entities | Relationship and purpose | Evidence |
| --- | --- | --- |
| users | Numeric ID/UUID, unique email, password hash, one role, optional club_id and league_id | models/user.go |
| players | Numeric ID/UUID, primary club_id, optional national_team_id, national/club shirts and personal fields | models/player.go |
| clubs, leagues, club_leagues | Club is the team identity consumed by players/matches. Many-to-many league membership | models/club.go, models/league.go |
| countries | Shared code/name/aliases and normalisation functions/triggers | Migration 20 and services/countries.go |
| matches | Home/away Club, optional League, date, nullable score and permanent ID/UUID | models/match.go |
| formations, lineup_players, substitutes, unavailable_players | Match/team squad selections and match-specific names/shirts/positions | Formation and participant models |
| match_events | Match, free-text team/player, event type, minute and description | models/match_event.go |
| analysis_events, analysis_event_stats | Match/video/type/second-based timestamp, player/team attribution and measured/AI observations | Analysis models and migrations 1/5/7 |
| player_stats, player_analysis_reports | Stored player totals and analyst-written match reports | Player stats/report models |
| videos, match_videos, match_video_uploads, upload_sessions | Footage metadata, linked sources and resumable upload flow | Video/upload models and migrations |
| video_analysis_jobs | External model job reference, status and raw/result metadata | Job migrations and services/video_jobs.go |
| video_analysis_reviews, video_analysis_review_revisions | Human correction document with version and immutable revision history | Migration 15 |
| national_callups | National selection independent of primary club identity | Migration 21 |
| player_club_histories | Trigger-appended primary club changes, previous/new shirts and timestamp | Migration 20 |
| player_career_entries, player_highlights | Sourced external career entries and linked/uploaded portfolio clips | Migration 22 |
| match_report_reviews, team_match_reports, match_ai_insights | Legacy match review, independent recipient team snapshots and saved AI answers | Migrations 9/10/23 |
| scout_ai_insights, scout_cv_deliveries, scout_cv_requests | AI allowance/evidence and recipient-specific recruitment/CV workflows | Migrations 16–18 |
| articles, article_tags | Existing editorial content | Existing models and baseline migration |

The source baseline contains sequences, triggers, indexes and existing soft-delete conventions. Inspect the migration SQL rather than rebuilding tables from this summary. Known migration risks include adopting the baseline on pre-existing databases and version/schema drift from opt-in AutoMigrate.

## Proposed extension model

Retain League as the competition identity and Club as the team identity used by existing callers. Add a parent Organisation for an academy, club organisation, school or institution. Avoid a second team table duplicating current Club rows. Require reviewed mappings where current records ambiguously represent organisations and squads.

```mermaid
erDiagram
    PERSON ||--o{ USER_ROLE_GRANT : holds
    PERSON ||--o| PLAYER : identifies
    PERSON ||--o| REFEREE_PROFILE : identifies
    PERSON ||--o{ STAFF_APPOINTMENT : appointed
    ORGANISATION ||--o{ CLUB : owns_teams
    LEAGUE ||--o{ COMPETITION_SEASON : has
    COMPETITION_SEASON ||--o{ COMPETITION_ENTRY : registers
    CLUB ||--o{ COMPETITION_ENTRY : enters
    PLAYER ||--o{ PLAYER_REGISTRATION : registers
    COMPETITION_ENTRY ||--o{ PLAYER_REGISTRATION : includes
    PLAYER ||--o{ SCHOOL_ENROLMENT : attends
    ORGANISATION ||--o{ SCHOOL_ENROLMENT : school
    MATCH ||--o{ MATCH_APPEARANCE : records
    PLAYER ||--o{ MATCH_APPEARANCE : appears
    MATCH ||--o{ MATCH_APPOINTMENT : assigns
    PERSON ||--o{ MATCH_APPOINTMENT : participates
    MATCH ||--o{ VERIFIED_MATCH_REVISION : publishes
```

The diagram is a proposal. Names may change during implementation to fit existing models. It does not assert created tables.

| Proposed records | Essential keys and integrity | Requirements |
| --- | --- | --- |
| persons and identity links | Permanent UUID; optional links from existing User/Player without re-keying; reviewed role/profile identity linking | DAT-01/02 |
| organisations and memberships | Country code, organisation type, approved contacts/logo, scoped verified membership periods | CMP-02, SEC-01 |
| competition seasons, age categories, rule versions | League FK, period, configurable eligibility reference date, duration/squad/substitution/points configuration, version | CMP-01/03 |
| competition entries | Season, team and category FKs; unique entry constraint appropriate to confirmed format | CMP-01/02 |
| player registrations | Existing Player FK, team/entry, start/end, status, source and federation reference where available | PLY-02, DAT-03 |
| passport extensions and measurements | Existing Player FK; optional federation reference/gender/region/positions/foot; sourced dated physical values | PLY-01/03 |
| school enrolments | Player, school organisation, optional school team, effective dates, level/scholarship and restricted classification | PLY-04/05 |
| staff appointments and representation | Person, organisation/team or player, role, start/end, verification and licence reference where applicable | PLY-06/07, STF-01 |
| guardianship and consent records | Verified adult/ward relationship, purpose, authority, period, evidence reference and revocation | SEC-02/04 |
| referee/professional profiles and qualifications | Person FK, unique profile identity, optional federation reference, dated classification/certification/source | REF-01/02, STF-01 |
| player movements and transfer requests | Player FK, origin/destination registrations, movement type, effective date, internal state, source and separate official approval evidence | TRF-01/02/03 |
| match appearances | Match, Player, represented team, registration reference where known, match shirt, starting/substitute role, verified participation intervals | MAT-02 |
| match staff/official appointments | Match, Person, configured role, represented team if applicable, source appointment and historical identity snapshot | MAT-03, REF-03 |
| verified event attribution | Optional decision official, communicating official, verified revision/source and video timestamp | REF-04, MAT-04 |
| verified match revisions and publication | Immutable approved source references, reviewer, audience/recipient and status | ANA-03, MAT-04, MST-08 |
| rights and audit records | Purpose/owner/consent references, restricted asset keys, retention decisions, actor/action/target/outcome without sensitive payload logging | SEC-02/03/04 |
| packages, entitlements and subscription history | Feature grant, subject User/Organisation, effective/expiry/revocation periods, configurable pricing, administrative actor | ACC-08 |

## Historical integrity rules

1. Existing player, club, league, user and match numeric keys/UUIDs remain unchanged. New display IDs are derived from permanent stored identity, never jersey or tracking ID.
2. New Person links remain nullable for legacy records until identity mapping is verified. Never merge people solely by name/DOB or silently infer that an account owns a player.
3. Concurrent school and academy registration is permitted. National selection remains separate. Eligibility constraints apply to the configured competition rather than a global single-registration assumption.
4. Date ranges require end after start. Enforce duplicate/overlap constraints at the correct team/season/role scope. Loan parent and represented team remain distinct.
5. Legacy transfer history is retained. Do not invent historical effective dates or official approval from a trigger timestamp. Store provenance and an unknown/unverified state where evidence is absent.
6. Match appearances and appointment snapshots take precedence over current team/staff pointers. Transfers do not mutate old lineups, event teams, report snapshots or verified revisions.
7. Completing a movement uses a transaction, row locks and retry/idempotency protection. Future-effective registrations cannot immediately change current-club compatibility projections.
8. Federation registration reference, identity verification and official eligibility approval are separate. Internal approval never automatically establishes federation approval.

## Indexing, audit and privacy

Use foreign keys for new relationships. Index organisation/season/category/status/date filters and Player/Person histories. Add unique constraints for source-scoped federation identifiers and repeated import/transition requests. Bound list/import pagination and files. Avoid N+1 roster/history queries.

Sensitive values belong in restricted tables/projections. Do not serialize GORM associations wholesale for new stakeholder audiences. Audit sensitive access, permission changes, exports, registration changes and approval transitions with actor, target, purpose, timestamp and outcome. Do not duplicate guardian contacts, full birth dates, documents or tokens into general logs.

## Migration and recovery

Use append-only SQL migration pairs after the current highest version. Add nullable/defaulted fields first, introduce verified links incrementally, then tighten constraints only after backfill validation. Keep AutoMigrate disabled in deployed environments.

Before release compare record counts, keys and historic samples on isolated staging, apply the proposed migration, exercise both legacy and academy paths, and test recovery. Down migrations are tested only on disposable data. A production rollback that would erase new registrations is unacceptable. See the deployment guide for backup, application rollback and forward-repair procedures.


## Implemented additive migrations 24–27

- 24: Person identities, Organisation, nullable legacy Person/Organisation links, competition seasons, age categories, versioned rules and season/team entries. Composite foreign keys prevent crossing season/category/rule boundaries.
- 25: dated scoped role grants with legacy provenance, verified guardian/representative relationships, purpose-specific consent records and access audit. These tables provide infrastructure; full administration/publication workflows remain incomplete.
- 26: restricted player passport, independently dated school history and honours. Verification is initially unverified; physical measurements require a date.
- 27: distinct legacy identity links without name-based merging; coach/manager/referee/assessor/commissioner registrations, dated team staff and match-specific staff/official appointments. No existing player UUID, club, lineup or event key is replaced.

These migration pairs passed isolated synthetic up/down/up checks. The configured remote database was read-only inspected at version 23 on 3 December 2026 and had not received these extensions at that time. Repository files alone do not update a running database. Current application models require the pending migrations before the new modules are used.


## Migration 28 — Controlled registration and publications

`leagues.competition_type` is constrained to club/academy/international and `signup_enabled` defaults false. `users.requested_role` records the requested professional role separately from actual authority. `account_access_requests` stores the selected competition and optional team or academy, a pending/approved/rejected decision, reviewer and review notes. One pending request per account is enforced. Approval and grant creation occur transactionally with current membership revalidation and access audit. Existing user role/club/league assignments are not backfilled or changed by this migration.

`match_publications` stores an explicit public headline/summary plus separate journalist notes, publisher, timestamps and withdrawal. It does not copy internal team report snapshots. Publishing requires an approved/distributed match review and a recorded result. Withdrawn records remain stored but are excluded from both dashboard lists and journalist downloads. Down migration is for disposable rehearsal only.
