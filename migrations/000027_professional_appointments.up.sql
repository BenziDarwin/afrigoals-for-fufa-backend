-- Link legacy identities without merging records based on names or birth dates.
ALTER TABLE public.persons ADD COLUMN legacy_player_id bigint UNIQUE REFERENCES public.players(id);
ALTER TABLE public.persons ADD COLUMN legacy_user_id bigint UNIQUE REFERENCES public.users(id);
INSERT INTO public.persons(uuid,full_name,legacy_player_id,created_at,updated_at)
SELECT gen_random_uuid(),name,id,now(),now() FROM public.players WHERE person_id IS NULL;
UPDATE public.players p SET person_id=n.id FROM public.persons n WHERE n.legacy_player_id=p.id AND p.person_id IS NULL;
INSERT INTO public.persons(uuid,full_name,legacy_user_id,created_at,updated_at)
SELECT gen_random_uuid(),COALESCE(NULLIF(btrim(full_name),''),email),id,now(),now() FROM public.users WHERE person_id IS NULL;
UPDATE public.users u SET person_id=n.id FROM public.persons n WHERE n.legacy_user_id=u.id AND u.person_id IS NULL;

CREATE TABLE public.professional_profiles (
 id bigserial PRIMARY KEY,person_id bigint NOT NULL REFERENCES public.persons(id),
 kind text NOT NULL CHECK(kind IN ('coach','manager','referee','assessor','commissioner')),
 federation_reference text NOT NULL DEFAULT '',classification text NOT NULL DEFAULT '',qualifications text NOT NULL DEFAULT '',
 status text NOT NULL CHECK(status IN ('unverified','active','inactive','suspended')),
 source text NOT NULL CHECK(btrim(source) <> ''),
 created_by bigint NOT NULL REFERENCES public.users(id),created_at timestamptz NOT NULL DEFAULT now(),UNIQUE(person_id,kind)
);
CREATE TABLE public.staff_appointments (
 id bigserial PRIMARY KEY,person_id bigint NOT NULL REFERENCES public.persons(id),club_id bigint NOT NULL REFERENCES public.clubs(id),
 role text NOT NULL CHECK(role IN ('head_coach','assistant_coach','development_coach','team_manager','academy_manager')),
 starts_on date NOT NULL,ends_on date,licence_reference text NOT NULL DEFAULT '',source text NOT NULL CHECK(btrim(source) <> ''),
 created_by bigint NOT NULL REFERENCES public.users(id),created_at timestamptz NOT NULL DEFAULT now(),CHECK(ends_on IS NULL OR ends_on>=starts_on)
);
CREATE INDEX idx_staff_team_dates ON public.staff_appointments(club_id,starts_on,ends_on);
CREATE TABLE public.match_appointments (
 id bigserial PRIMARY KEY,match_id bigint NOT NULL REFERENCES public.matches(id),person_id bigint NOT NULL REFERENCES public.persons(id),
 club_id bigint REFERENCES public.clubs(id),
 role text NOT NULL CHECK(role IN ('referee','assistant_referee_1','assistant_referee_2','fourth_official','var','avar','assessor','commissioner','head_coach','assistant_coach','team_manager')),
 source text NOT NULL CHECK(btrim(source) <> ''),created_by bigint NOT NULL REFERENCES public.users(id),created_at timestamptz NOT NULL DEFAULT now(),
 CHECK((club_id IS NOT NULL)=(role IN ('head_coach','assistant_coach','team_manager')))
);
CREATE UNIQUE INDEX idx_match_official_role ON public.match_appointments(match_id,role) WHERE club_id IS NULL;
CREATE UNIQUE INDEX idx_match_team_staff_role ON public.match_appointments(match_id,club_id,role) WHERE club_id IS NOT NULL;
