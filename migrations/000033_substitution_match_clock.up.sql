ALTER TABLE public.analysis_events ADD COLUMN IF NOT EXISTS match_clock_seconds integer CHECK (match_clock_seconds >= 0 AND match_clock_seconds <= 14400);
