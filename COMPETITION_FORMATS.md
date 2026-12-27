# Competition formats and season organisation

Access: Admin → Competition catalogue → Configure a competition. Category (club/international/academy) is independent from format (league/knockout/groups plus knockout). The selected competition reveals season creation and fixture organisation below the catalogue form.

1. Apply migrations/000035_competition_formats.up.sql through the existing database migration process, then restart the API.
2. Set the competition default format and save.
3. Create a dated season with its own format. Existing seasons retain league format; no historic fixtures are reclassified.
4. Use the existing fixtures manager to create matches. Select a season and assign each existing fixture a stage, group when applicable, round/matchday number, label and position.
5. For knockout fixtures, save the confirmed advancing team once the score is recorded. A drawn score never selects a winner automatically. Re-save the fixture to correct its position or clear the winner.
6. View season standings and bracket using the link in the manager. Public Matches → View Competition lists its seasons.

Tables use recorded scores with 3/1/0 points, goal difference, goals for, wins, name. Groups contain teams appearing in assigned fixtures, so unassigned teams are not fabricated. Knockout fixtures do not contribute to these tables. Results are recorded results, not an assertion of official approval.

Current scope: ordered single-match knockout rounds and explicit advancing teams; league/group standings; existing fixture reuse. No automatic seeding, connected bracket progression, two-leg aggregation, byes, configurable qualification/tie-break rules, or automatic promotion of winners into later fixtures. Managers assign later-round fixtures through the same form. Do not advertise these future features as implemented.

API: PUT /api/v1/seasons/:season_id/fixture-slot (existing season manager permission); GET /api/v1/public/competitions/:league_id/seasons; GET /api/v1/public/seasons/:season_id. Match assignment is unique across seasons; position unique within stage/group/round. Writes use a season lock and transaction. Existing player, match, club and league tables remain canonical.

Verification: frontend TypeScript; focused Go competition-slot validation, substitution and public-football tests. Browser visual verification and live migration application have not been performed for this change.

League managers now access this setup from Dashboard → My League and can save their assigned competition’s default format. Admin creation remains available. The API checks CanManageLeague for every read/write; unrelated managers are denied. Existing season formats are preserved.
