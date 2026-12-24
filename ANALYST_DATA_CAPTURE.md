# Analyst Data Capture

## Access and quickest workflow

Analyst dashboard → Data Capture → assigned match.

Quick Capture and pause-on-capture are enabled by default. If footage is playing, starting an action pauses it; a confirmed save resumes it. A failed save keeps the footage paused while the analyst retries. Pause-on-capture can be disabled under Capture settings. Confirm the team and half under Capture settings.

1. Start: click the ball location and choose the player. A restart event is saved.
2. Pass: click the destination and choose the receiver. The last confirmed receiver becomes the next passer. P explicitly arms the same action.
3. Choose players by clicking their jersey or typing the exact shirt number and pressing Enter. Missing/duplicate numbers require choosing a name.
4. C = carry, X = cross, S = shot, R = recovery, I = interception, F = incomplete pass, O = out of play, N = new possession.
5. Ctrl+Z undoes the latest saved event. Corrections remain in the audit history. Turn off Quick Capture for explicit Save/Enter and advanced controls.

The pitch uses manually selected 0–100 football coordinates. Video imagery is a reference, not a calibrated player-tracking camera. When the holder moves without a recorded carry, adjust the origin in advanced mode before recording the next pass. Configure attacking direction per team/period for progression and thirds; UNKNOWN produces unavailable directional metrics.

## Persistence and API

Use the canonical analysis_events table and existing /api/v1/analyst-matches/:match_id routes. Structured collection writes structured_version=1.

- POST /analysis-events: validated event, actor/receiver roles, numeric millisecond-precision playback time, coordinates, outcome and analyst provenance.
- PUT/PATCH /analysis-events/:id: validated correction with optional expected_revision conflict protection.
- DELETE /analysis-events/:id: audited deletion and possession rebuild.
- GET /analysis-events/:id/revisions: assigned analyst audit access.
- GET /team-behaviour: saved events, calculated geometry and observed-event metrics.
- GET /team-behaviour/possessions and /team-behaviour/sequences: persisted grouping.
- GET /analysis-events/:id/clip and POST /analysis-events/:id/regenerate-clip: evidence status and retry.

A client_event_id UUID identifies a capture across network retries. Reusing that identifier with different facts returns 409; retrying the original returns the existing event. The browser keeps the request in its local outbox before sending and shows Saved only after the server returns the persisted event ID. Failed requests can be retried after a refresh. The outbox requires browser storage; it is not a shared server draft system.

Match ownership, participant team membership, allowed roles, coordinate bounds, video ownership and timestamps are checked on the server. Client-supplied analyst identity is not trusted. Events, participants, corrections, phase links and evidence queue insertions commit together. Unchanged phases are not rewritten on every tag. The frontend uses the returned event immediately rather than blocking on a second read.

Possession durations describe the span of observed tagged actions, not measured continuous ball possession. Video/period boundaries cannot merge; restarting possession explicitly creates a boundary. Failed passes, stoppages and shots close the observed phase. A saved shot does not invent who controls the rebound.

## Database upgrade and deployment

Migrations 000029–000032 add structured events, participants/revisions, possessions/sequences, evidence jobs and capture idempotency. On 11 December 2026, the configured database was upgraded from version 28 to version 32 (clean). Its 1,444 existing analysis events were preserved. Migration 29 repairs a missing legacy unique constraint on analysis_events.id only when IDs are already distinct and non-null; it never renumbers or deletes events. For other environments, apply pending migrations using the project's existing migration process, then restart/rebuild the API and frontend.

With DATABASE_URL already supplied securely by the deployment environment:

```powershell
migrate -path migrations -database $env:DATABASE_URL version
migrate -path migrations -database $env:DATABASE_URL up
```

Do not use AUTO_MIGRATE as a substitute: it does not install the supporting SQL tables, constraints and indexes. The capture handler returns a readable 503 when the required schema is missing.

The API starts a background evidence worker. FFmpeg and the existing R2 configuration are required for real clip delivery. Saves queue evidence without waiting for encoding/uploads. Jobs retry three times, recover expired processing leases, and share overlapping windows. Automatic storage keys are separate from legacy event clip keys. A failed clip job does not discard a saved event.

## Verification and limits

Synthetic PostgreSQL integration covers migrations up/down/up, persisted event reload, actor/receiver roles, coordinate/timestamp validation, participant permissions, retry beyond five minutes, conflicting retry rejection, stale correction rejection, audit retention, evidence failure/retry/success using a synthetic cutter, and deletion. Pure tests cover geometry, sample recovery sequence, clip windows, sequential pass state and exact jersey selection.

The synthetic cutter does not exercise production FFmpeg/R2. Browser capture was unavailable (in-app browser timed out), so visual accessibility and real-game interaction times have not been measured. This work does not claim the entire earlier ten-phase AI/team-behaviour specification is complete.

The full repository test run currently also reports failures outside Data Capture: private-passport integration (nil response), academy organisation-scope approval, and team-report fixture foreign keys. Focused capture tests pass; the full repository suite is not green.

## Pass capture update — 14 December 2026

Passes can be drawn immediately: press P (optional for a fresh drag), drag from the actual start to end position, then select the passer and receiver. When the passer is already known for the selected team, only the receiver is required. Short clicks retain the existing point-by-point flow. A live yellow arrow follows the pointer and becomes the saved start/end coordinates.

Left goal / Right goal buttons confirm the selected team's attacking direction for the current half; the opponent is set to the opposite direction. The former unconditional right-pointing pitch arrow has been removed. Previously stored event directions are not rewritten by changing the capture preference. Clean pitch hides the video reference for location entry.

The roster reader now supports the API's legacy Go ID/ClubID fields as well as lowercase fields and uses national shirt numbers for international squads. This fixes the empty-player-list error without modifying player or club records.

## Simple mode (default)

The default screen now separates the watching video from the clean marking pitch and hides event history, sequence statistics and detailed settings. The analyst repeatedly chooses a player and clicks that player's pitch position. The first pair establishes the ball holder; the next pair records a completed pass from the previous holder. Each confirmed save automatically updates the next passer. The video pauses during collection and resumes after confirmation.

Pass, Shot, Ball won and Pass missed are the main action buttons. A known shooter is preselected for shots; shot outcomes appear only when needed. The current instruction tells the analyst whether to choose a player, click the pitch or choose an outcome. Undo last event and Cancel remain visible. Saved events opens history on demand; All tools restores the detailed controls and drag entry. Existing event storage, permissions and correction history are unchanged.
