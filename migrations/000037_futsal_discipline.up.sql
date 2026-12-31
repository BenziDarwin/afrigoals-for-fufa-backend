ALTER TABLE leagues ADD COLUMN discipline varchar(20) NOT NULL DEFAULT 'football' CHECK(discipline IN ('football','futsal'));
ALTER TABLE leagues ADD COLUMN game_settings jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(game_settings)='object');
ALTER TABLE clubs ADD COLUMN discipline varchar(20) NOT NULL DEFAULT 'football' CHECK(discipline IN ('football','futsal'));
ALTER TABLE matches ADD COLUMN discipline varchar(20) NOT NULL DEFAULT 'football' CHECK(discipline IN ('football','futsal'));
ALTER TABLE matches ADD COLUMN game_settings jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(game_settings)='object');
CREATE INDEX idx_leagues_discipline ON leagues(discipline) WHERE deleted_at IS NULL;
CREATE INDEX idx_clubs_discipline ON clubs(discipline) WHERE deleted_at IS NULL;
CREATE INDEX idx_matches_discipline ON matches(discipline,league_id,date) WHERE deleted_at IS NULL;
