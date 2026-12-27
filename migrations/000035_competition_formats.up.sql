ALTER TABLE public.leagues ADD COLUMN IF NOT EXISTS competition_format text NOT NULL DEFAULT 'league' CHECK (competition_format IN ('league','knockout','groups_knockout'));
ALTER TABLE public.competition_seasons ADD COLUMN IF NOT EXISTS competition_format text NOT NULL DEFAULT 'league' CHECK (competition_format IN ('league','knockout','groups_knockout'));

CREATE TABLE IF NOT EXISTS competition_fixture_slots (
 id bigserial PRIMARY KEY,
 season_id bigint NOT NULL REFERENCES competition_seasons(id),
 match_id bigint NOT NULL UNIQUE REFERENCES matches(id),
 stage text NOT NULL CHECK(stage IN ('league','group','knockout')),
 group_name text NOT NULL DEFAULT '',
 round_number integer NOT NULL DEFAULT 1 CHECK(round_number BETWEEN 1 AND 128),
 round_name text NOT NULL DEFAULT '',
 bracket_slot integer NOT NULL DEFAULT 1 CHECK(bracket_slot BETWEEN 1 AND 1024),
 winner_club_id bigint REFERENCES clubs(id),
 UNIQUE(season_id,stage,group_name,round_number,bracket_slot)
);
CREATE INDEX IF NOT EXISTS competition_fixture_slots_season ON competition_fixture_slots(season_id);
