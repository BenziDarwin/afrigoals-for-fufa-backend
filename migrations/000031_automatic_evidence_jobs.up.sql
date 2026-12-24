CREATE TABLE public.evidence_jobs (
 id bigserial PRIMARY KEY,match_id bigint NOT NULL REFERENCES public.matches(id) ON DELETE CASCADE,
 video_id bigint NOT NULL REFERENCES public.videos(id),clip_id bigint REFERENCES public.clips(id) ON DELETE SET NULL,
 start_time double precision NOT NULL,end_time double precision NOT NULL CHECK(end_time>start_time),
 status text NOT NULL DEFAULT 'QUEUED' CHECK(status IN ('QUEUED','PROCESSING','READY','FAILED')),
 attempts integer NOT NULL DEFAULT 0,available_at timestamptz NOT NULL DEFAULT now(),
 lease_until timestamptz,last_error text NOT NULL DEFAULT '',created_by bigint NOT NULL REFERENCES public.users(id),
 created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_evidence_claim ON public.evidence_jobs(status,available_at);
CREATE INDEX idx_evidence_overlap ON public.evidence_jobs(match_id,video_id,start_time,end_time);
CREATE TABLE public.evidence_event_links (
 event_id bigint PRIMARY KEY REFERENCES public.analysis_events(id) ON DELETE CASCADE,
 job_id bigint NOT NULL REFERENCES public.evidence_jobs(id) ON DELETE CASCADE,
 event_revision integer NOT NULL
);
CREATE INDEX idx_evidence_job_links ON public.evidence_event_links(job_id);
