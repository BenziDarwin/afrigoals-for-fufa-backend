-- A retry after a lost response must return the original persisted event.
ALTER TABLE public.analysis_events
 ADD COLUMN client_event_id uuid,
 ADD COLUMN client_payload_hash text;
CREATE UNIQUE INDEX idx_analysis_client_event ON public.analysis_events(match_id,created_by,client_event_id) WHERE client_event_id IS NOT NULL;

ALTER TABLE public.possessions ADD COLUMN facts_hash text NOT NULL DEFAULT '';
