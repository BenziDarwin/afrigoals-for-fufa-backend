ALTER TABLE public.leagues ADD COLUMN competition_type text NOT NULL DEFAULT 'club' CHECK(competition_type IN ('club','academy','international'));
ALTER TABLE public.leagues ADD COLUMN signup_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE public.users ADD COLUMN requested_role varchar(50) NOT NULL DEFAULT '';
CREATE TABLE public.account_access_requests (
 id bigserial PRIMARY KEY,user_id bigint NOT NULL REFERENCES public.users(id),role varchar(50) NOT NULL,
 league_id bigint NOT NULL REFERENCES public.leagues(id),club_id bigint REFERENCES public.clubs(id),organisation_id bigint REFERENCES public.organisations(id),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected')),
 review_notes text NOT NULL DEFAULT '',reviewed_by bigint REFERENCES public.users(id),reviewed_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK(num_nonnulls(club_id,organisation_id)<=1),
 CHECK(status='pending' OR (reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL))
);
CREATE UNIQUE INDEX idx_pending_account_access ON public.account_access_requests(user_id) WHERE status='pending';
CREATE TABLE public.match_publications (
 id bigserial PRIMARY KEY,match_id bigint NOT NULL UNIQUE REFERENCES public.matches(id),
 headline text NOT NULL,summary text NOT NULL,media_notes text NOT NULL DEFAULT '',
 published_by bigint NOT NULL REFERENCES public.users(id),published_at timestamptz NOT NULL DEFAULT now(),
 withdrawn_at timestamptz,updated_at timestamptz NOT NULL DEFAULT now()
);
