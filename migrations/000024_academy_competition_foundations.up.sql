-- Additive foundations. Existing player/team/match keys and records are retained.
CREATE TABLE public.persons (
 id bigserial PRIMARY KEY,
 uuid uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
 full_name text NOT NULL CHECK (btrim(full_name) <> ''),
 country_code varchar(2) REFERENCES public.countries(code),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE public.players ADD COLUMN person_id bigint REFERENCES public.persons(id);
ALTER TABLE public.users ADD COLUMN person_id bigint REFERENCES public.persons(id);
CREATE UNIQUE INDEX idx_player_person ON public.players(person_id) WHERE person_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX idx_user_person ON public.users(person_id) WHERE person_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE public.organisations (
 id bigserial PRIMARY KEY,
 uuid uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
 name text NOT NULL CHECK (btrim(name) <> ''),
 kind text NOT NULL CHECK (kind IN ('academy','club','school','institution')),
 country_code varchar(2) NOT NULL REFERENCES public.countries(code),
 logo_url text NOT NULL DEFAULT '',
 created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX idx_organisation_identity ON public.organisations(lower(btrim(name)),kind,country_code);
ALTER TABLE public.clubs ADD COLUMN organisation_id bigint REFERENCES public.organisations(id);
CREATE INDEX idx_club_organisation ON public.clubs(organisation_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_organisation_team_name ON public.clubs(organisation_id,lower(btrim(name))) WHERE organisation_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE public.competition_seasons (
 id bigserial PRIMARY KEY,
 uuid uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
 league_id bigint NOT NULL REFERENCES public.leagues(id),
 name text NOT NULL CHECK (btrim(name) <> ''),
 starts_on date NOT NULL,
 ends_on date NOT NULL CHECK (ends_on >= starts_on),
 created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(id,league_id)
);
CREATE UNIQUE INDEX idx_competition_season_name ON public.competition_seasons(league_id,lower(btrim(name)));
CREATE INDEX idx_competition_season_dates ON public.competition_seasons(league_id,starts_on,ends_on);

CREATE TABLE public.age_categories (
 id bigserial PRIMARY KEY,
 season_id bigint NOT NULL REFERENCES public.competition_seasons(id),
 name text NOT NULL CHECK (btrim(name) <> ''),
 minimum_age integer CHECK (minimum_age >= 0),
 maximum_age integer CHECK (maximum_age >= 0),
 eligibility_date date,
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (minimum_age IS NULL OR maximum_age IS NULL OR minimum_age <= maximum_age),
 CHECK ((minimum_age IS NULL AND maximum_age IS NULL) OR eligibility_date IS NOT NULL),
 UNIQUE(id,season_id)
);
CREATE UNIQUE INDEX idx_age_category_name ON public.age_categories(season_id,lower(btrim(name)));

CREATE TABLE public.competition_rules (
 id bigserial PRIMARY KEY,
 season_id bigint NOT NULL REFERENCES public.competition_seasons(id),
 age_category_id bigint NOT NULL,
 name text NOT NULL CHECK (btrim(name) <> ''),
 version integer NOT NULL CHECK(version > 0),
 duration_minutes integer NOT NULL CHECK(duration_minutes > 0),
 starting_players integer NOT NULL CHECK(starting_players > 0),
 maximum_squad_size integer NOT NULL CHECK(maximum_squad_size >= starting_players),
 maximum_substitutions integer CHECK(maximum_substitutions >= 0),
 points_for_win integer NOT NULL CHECK(points_for_win >= 0),
 points_for_draw integer NOT NULL CHECK(points_for_draw >= 0),
 points_for_loss integer NOT NULL CHECK(points_for_loss >= 0),
 created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(age_category_id,season_id) REFERENCES public.age_categories(id,season_id),
 UNIQUE(id,season_id,age_category_id),
 UNIQUE(season_id,age_category_id,version)
);

CREATE TABLE public.competition_entries (
 id bigserial PRIMARY KEY,
 season_id bigint NOT NULL REFERENCES public.competition_seasons(id),
 club_id bigint NOT NULL REFERENCES public.clubs(id),
 age_category_id bigint NOT NULL,
 rule_id bigint NOT NULL,
 created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(age_category_id,season_id) REFERENCES public.age_categories(id,season_id),
 FOREIGN KEY(rule_id,season_id,age_category_id) REFERENCES public.competition_rules(id,season_id,age_category_id),
 UNIQUE(season_id,club_id,age_category_id)
);
CREATE INDEX idx_competition_entry_club ON public.competition_entries(club_id,season_id);
