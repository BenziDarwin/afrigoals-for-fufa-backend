-- Historical imports retain provenance and distinguish date-only fixtures from known kickoffs.
ALTER TABLE public.matches ADD COLUMN IF NOT EXISTS kickoff_confirmed boolean NOT NULL DEFAULT true;
ALTER TABLE public.competition_seasons
 ADD COLUMN IF NOT EXISTS points_for_win integer NOT NULL DEFAULT 3 CHECK(points_for_win>=0),
 ADD COLUMN IF NOT EXISTS points_for_draw integer NOT NULL DEFAULT 1 CHECK(points_for_draw>=0),
 ADD COLUMN IF NOT EXISTS points_for_loss integer NOT NULL DEFAULT 0 CHECK(points_for_loss>=0),
 ADD COLUMN IF NOT EXISTS bonus_win_margin integer NOT NULL DEFAULT 0 CHECK(bonus_win_margin>=0),
 ADD COLUMN IF NOT EXISTS bonus_win_points integer NOT NULL DEFAULT 0 CHECK(bonus_win_points>=0),
 ADD COLUMN IF NOT EXISTS historical_import jsonb NOT NULL DEFAULT '{}'::jsonb;
