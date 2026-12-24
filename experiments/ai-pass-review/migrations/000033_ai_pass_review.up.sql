CREATE TABLE public.ai_pass_candidates (
 id bigserial PRIMARY KEY,match_id bigint NOT NULL REFERENCES public.matches(id) ON DELETE CASCADE,
 video_id bigint NOT NULL REFERENCES public.videos(id),job_id bigint NOT NULL REFERENCES public.video_analysis_jobs(id),
 candidate_key text NOT NULL,proposal jsonb NOT NULL,confidence double precision CHECK(confidence BETWEEN 0 AND 1),
 status text NOT NULL DEFAULT 'PENDING' CHECK(status IN ('PENDING','ACCEPTED','EDITED','REJECTED')),
 event_id bigint REFERENCES public.analysis_events(id) ON DELETE SET NULL,
 revision integer NOT NULL DEFAULT 1,reviewed_by bigint REFERENCES public.users(id),reviewed_at timestamptz,
 review_notes text NOT NULL DEFAULT '',final_facts jsonb,created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(job_id,candidate_key)
);
CREATE INDEX idx_ai_pass_review_queue ON public.ai_pass_candidates(match_id,video_id,status,id);
