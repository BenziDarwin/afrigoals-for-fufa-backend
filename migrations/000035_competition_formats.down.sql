DROP TABLE IF EXISTS competition_fixture_slots;
ALTER TABLE public.competition_seasons DROP COLUMN IF EXISTS competition_format;
ALTER TABLE public.leagues DROP COLUMN IF EXISTS competition_format;
