CREATE TABLE public.possessions (
 id bigserial PRIMARY KEY, match_id bigint NOT NULL REFERENCES public.matches(id) ON DELETE CASCADE,
 team_id bigint NOT NULL REFERENCES public.clubs(id), video_id bigint REFERENCES public.videos(id), period integer NOT NULL,
 start_time double precision NOT NULL, end_time double precision NOT NULL,
 start_event_id bigint NOT NULL REFERENCES public.analysis_events(id) ON DELETE CASCADE,
 end_event_id bigint NOT NULL REFERENCES public.analysis_events(id) ON DELETE CASCADE,
 outcome text NOT NULL, duration double precision NOT NULL CHECK(duration>=0),
 created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(start_event_id)
);
CREATE INDEX idx_possession_match ON public.possessions(match_id,team_id,start_time);
CREATE TABLE public.sequences (
 id bigserial PRIMARY KEY, match_id bigint NOT NULL REFERENCES public.matches(id) ON DELETE CASCADE,
 possession_id bigint NOT NULL REFERENCES public.possessions(id) ON DELETE CASCADE,
 team_id bigint NOT NULL REFERENCES public.clubs(id), start_event_id bigint NOT NULL REFERENCES public.analysis_events(id) ON DELETE CASCADE,
 start_time double precision NOT NULL,end_time double precision NOT NULL,duration double precision NOT NULL,
 start_x double precision,start_y double precision,end_x double precision,end_y double precision,
 event_count integer NOT NULL,pass_count integer NOT NULL,carry_count integer NOT NULL,
 players_involved jsonb NOT NULL,progression_distance double precision NOT NULL,
 outcome text NOT NULL,sequence_type text NOT NULL, reached_final_third boolean NOT NULL DEFAULT false,
 review_status text NOT NULL DEFAULT 'PENDING' CHECK(review_status IN ('PENDING','ACCEPTED','EDITED','REJECTED')),
 review_notes text NOT NULL DEFAULT '', reviewed_by bigint REFERENCES public.users(id),
 UNIQUE(start_event_id)
);
CREATE INDEX idx_sequence_match ON public.sequences(match_id,team_id,start_time);
ALTER TABLE public.analysis_events ADD COLUMN possession_id bigint REFERENCES public.possessions(id) ON DELETE SET NULL,
 ADD COLUMN sequence_id bigint REFERENCES public.sequences(id) ON DELETE SET NULL,
 ADD COLUMN possession_boundary text NOT NULL DEFAULT '' CHECK(possession_boundary IN ('','START','END'));
CREATE INDEX idx_analysis_possession ON public.analysis_events(possession_id);
CREATE INDEX idx_analysis_sequence ON public.analysis_events(sequence_id);
