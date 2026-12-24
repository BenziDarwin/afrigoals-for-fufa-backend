DROP TABLE public.match_publications;
DROP TABLE public.account_access_requests;
ALTER TABLE public.users DROP COLUMN requested_role;
ALTER TABLE public.leagues DROP COLUMN signup_enabled;
ALTER TABLE public.leagues DROP COLUMN competition_type;
