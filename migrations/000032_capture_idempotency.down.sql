DROP INDEX public.idx_analysis_client_event;
ALTER TABLE public.analysis_events DROP COLUMN client_event_id,DROP COLUMN client_payload_hash;

ALTER TABLE public.possessions DROP COLUMN facts_hash;
