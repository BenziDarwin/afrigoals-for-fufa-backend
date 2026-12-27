ALTER TABLE public.formations ADD COLUMN IF NOT EXISTS captain_player_id bigint REFERENCES public.players(id);
