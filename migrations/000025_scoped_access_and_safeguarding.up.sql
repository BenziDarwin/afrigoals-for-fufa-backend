CREATE TABLE public.role_grants (
 id bigserial PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES public.users(id),
 role varchar(50) NOT NULL,
 organisation_id bigint REFERENCES public.organisations(id),
 league_id bigint REFERENCES public.leagues(id),
 club_id bigint REFERENCES public.clubs(id),
 match_id bigint REFERENCES public.matches(id),
 person_id bigint REFERENCES public.persons(id),
 starts_at timestamptz NOT NULL,
 ends_at timestamptz,
 revoked_at timestamptz,
 granted_by bigint NOT NULL REFERENCES public.users(id),
 source text NOT NULL DEFAULT 'administrator',
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (num_nonnulls(organisation_id,league_id,club_id,match_id,person_id) <= 1),
 CHECK (ends_at IS NULL OR ends_at > starts_at)
);
CREATE INDEX idx_role_grant_access ON public.role_grants(user_id,role,starts_at,ends_at) WHERE revoked_at IS NULL;

-- Preserve existing explicit account assignments with their legacy provenance.
INSERT INTO public.role_grants(user_id,role,club_id,league_id,starts_at,granted_by,source)
SELECT id,role,
 CASE WHEN role='club_manager' THEN club_id END,
 CASE WHEN role='league' THEN league_id END,
 COALESCE(created_at,now()),id,'legacy_assignment'
FROM public.users WHERE deleted_at IS NULL AND (
 role='afrigoals_admin' OR (role='club_manager' AND club_id IS NOT NULL)
 OR (role='league' AND league_id IS NOT NULL));
INSERT INTO public.role_grants(user_id,role,match_id,starts_at,granted_by,source)
SELECT u.id,'data_analyst',m.match_id,COALESCE(u.created_at,now()),u.id,'legacy_match_assignment'
FROM public.users u JOIN public.match_analysts m ON m.user_id=u.id
WHERE u.deleted_at IS NULL AND u.role='data_analyst';

CREATE TABLE public.safeguarding_relationships (
 id bigserial PRIMARY KEY,
 person_id bigint NOT NULL REFERENCES public.persons(id),
 related_person_id bigint NOT NULL REFERENCES public.persons(id),
 kind text NOT NULL CHECK(kind IN ('guardian','representative')),
 starts_at timestamptz NOT NULL,
 ends_at timestamptz,
 verification_status text NOT NULL DEFAULT 'unverified' CHECK(verification_status IN ('unverified','verified','rejected')),
 adult_authority_verified boolean NOT NULL DEFAULT false,
 evidence_key text NOT NULL DEFAULT '',
 verified_by bigint REFERENCES public.users(id),
 verified_at timestamptz,
 created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK(person_id <> related_person_id),
 CHECK(ends_at IS NULL OR ends_at > starts_at),
 CHECK(verification_status <> 'verified' OR (verified_by IS NOT NULL AND verified_at IS NOT NULL AND adult_authority_verified AND btrim(evidence_key) <> ''))
);
CREATE INDEX idx_safeguarding_person ON public.safeguarding_relationships(person_id,related_person_id,kind,starts_at,ends_at);

CREATE TABLE public.consent_records (
 id bigserial PRIMARY KEY,
 person_id bigint NOT NULL REFERENCES public.persons(id),
 given_by_person_id bigint NOT NULL REFERENCES public.persons(id),
 purpose text NOT NULL CHECK(purpose IN ('registration','education','photo_publication','video_publication','profile_publication','recruitment','representation')),
 status text NOT NULL CHECK(status IN ('pending','given','revoked')),
 starts_at timestamptz NOT NULL,
 ends_at timestamptz,
 revoked_at timestamptz,
 evidence_key text NOT NULL DEFAULT '',
 recorded_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK(ends_at IS NULL OR ends_at > starts_at),
 CHECK(status <> 'given' OR btrim(evidence_key) <> '')
);
CREATE INDEX idx_consent_access ON public.consent_records(person_id,purpose,status,starts_at,ends_at) WHERE revoked_at IS NULL;

CREATE TABLE public.access_audits (
 id bigserial PRIMARY KEY,
 actor_id bigint REFERENCES public.users(id),
 action text NOT NULL,
 resource_type text NOT NULL,
 resource_id bigint NOT NULL,
 purpose text NOT NULL,
 outcome text NOT NULL CHECK(outcome IN ('allowed','denied')),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_access_audit_resource ON public.access_audits(resource_type,resource_id,created_at);
CREATE INDEX idx_access_audit_actor ON public.access_audits(actor_id,created_at);
