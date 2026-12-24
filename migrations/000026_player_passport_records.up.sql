CREATE TABLE public.player_passports (
 id bigserial PRIMARY KEY,
 player_id bigint NOT NULL UNIQUE REFERENCES public.players(id),
 federation_reference text NOT NULL DEFAULT '',
 registered_name text NOT NULL DEFAULT '',
 gender text NOT NULL DEFAULT '', district text NOT NULL DEFAULT '', region text NOT NULL DEFAULT '',
 preferred_foot text NOT NULL DEFAULT '' CHECK(preferred_foot IN ('','left','right','both','unknown')),
 secondary_position text NOT NULL DEFAULT '',
 height_cm numeric CHECK(height_cm > 0 AND height_cm < 300),
 weight_kg numeric CHECK(weight_kg > 0 AND weight_kg < 400), measured_on date,
 verification_status text NOT NULL DEFAULT 'unverified' CHECK(verification_status IN ('unverified','verified','rejected')),
 verification_source text NOT NULL DEFAULT '',
 verified_by bigint REFERENCES public.users(id), verified_at timestamptz,
 updated_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK((height_cm IS NULL AND weight_kg IS NULL) OR measured_on IS NOT NULL),
 CHECK(verification_status <> 'verified' OR (verified_by IS NOT NULL AND verified_at IS NOT NULL AND btrim(verification_source) <> ''))
);
CREATE TABLE public.player_educations (
 id bigserial PRIMARY KEY, player_id bigint NOT NULL REFERENCES public.players(id),
 institution text NOT NULL CHECK(btrim(institution) <> ''),
 country_code char(2) NOT NULL REFERENCES public.countries(code),
 region text NOT NULL DEFAULT '', level text NOT NULL DEFAULT '', school_team text NOT NULL DEFAULT '', scholarship text NOT NULL DEFAULT '',
 starts_on date NOT NULL, ends_on date, source text NOT NULL CHECK(btrim(source) <> ''),
 created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(ends_on IS NULL OR ends_on >= starts_on)
);
CREATE INDEX idx_education_player_dates ON public.player_educations(player_id,starts_on,ends_on);
CREATE TABLE public.player_honours (
 id bigserial PRIMARY KEY,player_id bigint NOT NULL REFERENCES public.players(id),
 title text NOT NULL CHECK(btrim(title) <> ''), awarded_on date NOT NULL,
 organisation text NOT NULL DEFAULT '',source text NOT NULL CHECK(btrim(source) <> ''),
 created_by bigint NOT NULL REFERENCES public.users(id),created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_honour_player_date ON public.player_honours(player_id,awarded_on);
