-- Older installations created analysis_events without a key on its numeric ID.
-- Repair the identity constraint without changing or renumbering any event.
DO $$
BEGIN
 IF NOT EXISTS (
   SELECT 1 FROM pg_index i JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attname='id'
   WHERE i.indrelid='public.analysis_events'::regclass AND i.indisunique AND i.indisvalid
     AND i.indpred IS NULL AND i.indexprs IS NULL AND i.indnkeyatts=1 AND i.indkey[0]=a.attnum
 ) THEN
   IF EXISTS(SELECT 1 FROM public.analysis_events WHERE id IS NULL)
      OR EXISTS(SELECT 1 FROM public.analysis_events GROUP BY id HAVING count(*)>1) THEN
     RAISE EXCEPTION 'analysis_events IDs must be non-null and unique before upgrading; no events have been changed';
   END IF;
   ALTER TABLE public.analysis_events ADD CONSTRAINT analysis_events_id_key UNIQUE(id);
 END IF;
END $$;

-- Extend the canonical analyst events; legacy coordinates remain unknown.
ALTER TABLE public.analysis_events
 ADD COLUMN structured_version integer NOT NULL DEFAULT 0 CHECK(structured_version IN (0,1)),
 ADD COLUMN start_x double precision,
 ADD COLUMN start_y double precision,
 ADD COLUMN end_x double precision,
 ADD COLUMN end_y double precision,
 ADD COLUMN period integer NOT NULL DEFAULT 0 CHECK(period BETWEEN 0 AND 4),
 ADD COLUMN attacking_direction text NOT NULL DEFAULT 'UNKNOWN' CHECK(attacking_direction IN ('UNKNOWN','LEFT_TO_RIGHT','RIGHT_TO_LEFT')),
 ADD COLUMN source text NOT NULL DEFAULT 'LEGACY' CHECK(source IN ('LEGACY','ANALYST','AI','AI_CONFIRMED','IMPORT')),
 ADD COLUMN updated_by bigint REFERENCES public.users(id),
 ADD COLUMN revision integer NOT NULL DEFAULT 0,
 ADD CONSTRAINT analysis_start_pair CHECK((start_x IS NULL)=(start_y IS NULL)),
 ADD CONSTRAINT analysis_end_pair CHECK((end_x IS NULL)=(end_y IS NULL)),
 ADD CONSTRAINT analysis_end_needs_start CHECK(end_x IS NULL OR start_x IS NOT NULL),
 ADD CONSTRAINT analysis_pitch_bounds CHECK((start_x IS NULL OR start_x BETWEEN 0 AND 100) AND (start_y IS NULL OR start_y BETWEEN 0 AND 100) AND (end_x IS NULL OR end_x BETWEEN 0 AND 100) AND (end_y IS NULL OR end_y BETWEEN 0 AND 100));

CREATE TABLE public.event_participants (
 id bigserial PRIMARY KEY,
 event_id bigint NOT NULL REFERENCES public.analysis_events(id) ON DELETE CASCADE,
 player_id bigint NOT NULL REFERENCES public.players(id),
 role text NOT NULL CHECK(role IN ('ACTOR','RECEIVER','OPPONENT','TACKLER','DRIBBLER','ASSISTER','SHOOTER','GOALKEEPER','WINNER','LOSER')),
 UNIQUE(event_id,player_id,role)
);
CREATE UNIQUE INDEX idx_event_actor ON public.event_participants(event_id) WHERE role='ACTOR';
CREATE UNIQUE INDEX idx_event_receiver ON public.event_participants(event_id) WHERE role='RECEIVER';
CREATE INDEX idx_participant_player ON public.event_participants(player_id,event_id);
CREATE INDEX idx_analysis_team_time ON public.analysis_events(match_id,team_id,timestamp_seconds,id);

CREATE TABLE public.analysis_event_revisions (
 id bigserial PRIMARY KEY,
 event_id bigint REFERENCES public.analysis_events(id) ON DELETE SET NULL,
 original_event_id bigint NOT NULL,
 match_id bigint NOT NULL REFERENCES public.matches(id),
 revision integer NOT NULL,
 action text NOT NULL CHECK(action IN ('CREATE','UPDATE','DELETE')),
 before_snapshot jsonb,
 after_snapshot jsonb,
 changed_by bigint NOT NULL REFERENCES public.users(id),
 reason text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_analysis_revision_history ON public.analysis_event_revisions(match_id,original_event_id,id);
