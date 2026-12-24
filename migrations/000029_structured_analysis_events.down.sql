-- Retain a repaired legacy analysis_events ID key: it protects existing identity references.
DROP TABLE public.analysis_event_revisions;
DROP TABLE public.event_participants;
DROP INDEX public.idx_analysis_team_time;
ALTER TABLE public.analysis_events
 DROP CONSTRAINT analysis_pitch_bounds, DROP CONSTRAINT analysis_end_needs_start,
 DROP CONSTRAINT analysis_end_pair, DROP CONSTRAINT analysis_start_pair,
 DROP COLUMN revision, DROP COLUMN updated_by, DROP COLUMN source,
 DROP COLUMN attacking_direction, DROP COLUMN period,
 DROP COLUMN end_y, DROP COLUMN end_x, DROP COLUMN start_y, DROP COLUMN start_x,
 DROP COLUMN structured_version;
