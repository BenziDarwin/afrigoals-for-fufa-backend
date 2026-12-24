-- Disposable staging rollback only. Preserve populated production records.
DROP TABLE public.competition_entries;
DROP TABLE public.competition_rules;
DROP TABLE public.age_categories;
DROP TABLE public.competition_seasons;
ALTER TABLE public.clubs DROP COLUMN organisation_id;
DROP TABLE public.organisations;
ALTER TABLE public.users DROP COLUMN person_id;
ALTER TABLE public.players DROP COLUMN person_id;
DROP TABLE public.persons;
