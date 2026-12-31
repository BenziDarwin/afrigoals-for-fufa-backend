-- Development rollback only: exported competition/match settings must be preserved first.
DROP INDEX idx_matches_discipline;
DROP INDEX idx_clubs_discipline;
DROP INDEX idx_leagues_discipline;
ALTER TABLE matches DROP COLUMN game_settings, DROP COLUMN discipline;
ALTER TABLE clubs DROP COLUMN discipline;
ALTER TABLE leagues DROP COLUMN game_settings, DROP COLUMN discipline;
