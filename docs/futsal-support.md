# Futsal in the shared Afrigoals workflow

Futsal uses the existing leagues, clubs, players, matches, formations, analysis events, evidence clips and report distribution. No parallel futsal-only event or player tables were created. The reference images guide the navy/blue/white format cards, court treatment and public navigation; the names, scores, ratings and statistics in those images were not imported as factual data.

## Where to access it

- Administrator: `/dashboard/admin/competition-catalog` → create a competition with Playing discipline = Futsal. Keep Club / Academy / International and League / Knockout / Groups + knockout as independent choices. Assign its league manager through the existing user/access controls.
- League manager: My League (`/dashboard/league-manager/league`) → Playing format & match rules. Select the five-a-side preset, six-a-side custom variant, or another configured size. Save the rules before creating fixtures. Register/approve teams, manage fixtures and assign analysts through the existing screens.
- Teams: create a separate Futsal team through the existing club creation dialog. Teams and competitions must have matching disciplines. The club manager manages its players and match formations in the existing Players and Matches screens. Fixo, Ala, Pivot and Universal are available as player position labels.
- Analyst: assigned matches keep the existing event collection and report controls. Data Capture shows a blue futsal court. Pass geometry and derived phases use the match's court dimensions; rolling substitutions allow eligible players to leave and re-enter. Dismissed players cannot re-enter.
- Public/stakeholders: Matches → Futsal (`/matches?category=futsal`) lists real configured futsal competitions and fixtures. Public competition pages retain standings or knockout according to format. Lineups use the court palette. Private reports continue through analyst submission → league review → team-specific distribution, unchanged.

## Rules and persistence

The initial futsal preset is 5 starters, 2 periods of 20 minutes, 9 bench places, rolling substitutions, stopped-clock metadata and a 40 × 20 m reference court. Six-a-side and other sizes are explicitly custom variants. Settings can be adjusted by the authorised competition manager. Court dimensions remain reference dimensions, not calibrated tracking measurements.

The league stores discipline and game_settings. A new match snapshots both at creation, so later competition-rule edits do not rewrite an existing match. Existing football records retain football defaults. Changing an established competition's discipline is rejected when it already has fixtures or teams from another discipline; create a separate competition instead. Futsal starting lineups are bounded by that match's team size and bench limit, and selected club players must belong to the team.

Derived futsal thresholds are centralised in services/game_settings.go: 4 m progression gain, 15 m long pass, 5 m short pass, 10 m lateral switch and 2 m lateral tolerance. These are Afrigoals operational definitions, not a claim of universal tactical thresholds. Penalty-area entry uses the court's six-metre area and goal-post geometry. Coordinates remain 0–100. The existing asynchronous evidence pipeline is reused.

Stopped-clock configuration does not infer live clock stoppages from video. Analyst video timestamps remain video-relative; match-clock corrections remain separate. This change does not implement an official referee timekeeper, automatic accumulated-foul sanctions, team timeout enforcement, dismissal replacement timing or autonomous futsal video detection. Those require explicit event/rule handling rather than invented conclusions.

## Migration and activation

Migration 000037_futsal_discipline.up.sql adds discipline to leagues, clubs and matches, JSON match-rule settings to leagues/matches, and filtered indexes. It was applied to the configured database and verified as clean version 37. The normal migration CLI hit a pooled-connection prepared-statement error; the identical migration was executed with psql inside one transaction that checked clean version 36 and advanced the migration ledger only after all statements succeeded.

Restart the existing Go API process with `go run main.go` to load the changed handlers. Refresh/restart the existing Next development process as needed. Do not launch a second API on port 6767. A later, explicit user request added a clearly labelled Demo Afrigoals Futsal League. See futsal-demo-guide.md for the synthetic dataset, scoped test accounts and the updated catalogue-based signup flow.

## Verification

TypeScript noEmit passes. Seventeen frontend logic tests cover futsal filtering, presets, custom formats, formation sizes and existing competition/bracket behavior. Backend tests cover default rules, court geometry, rolling re-entry, dismissal exclusion and football substitution behavior. The opt-in TestFutsalWorkflowRollback creates fixtures inside a rolled-back transaction, exercises public projections and league-manager settings persistence, verifies 403 for another league and verifies existing-match snapshots are preserved. Stored-data read-only verification also passes for the existing academy import and public fixture/lineup APIs. Test fixtures are not persisted.

Browser visual verification is blocked: both the in-app CUA kernel and the native node_repl fallback fail to initialize with `failed to write kernel assets: The system cannot find the path specified (os error 3)`. No current screenshot-based fidelity claim is made.
