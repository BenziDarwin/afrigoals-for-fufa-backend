ALTER TABLE public.competition_seasons DROP COLUMN IF EXISTS historical_import, DROP COLUMN IF EXISTS bonus_win_points, DROP COLUMN IF EXISTS bonus_win_margin, DROP COLUMN IF EXISTS points_for_loss, DROP COLUMN IF EXISTS points_for_draw, DROP COLUMN IF EXISTS points_for_win;
ALTER TABLE public.matches DROP COLUMN IF EXISTS kickoff_confirmed;
