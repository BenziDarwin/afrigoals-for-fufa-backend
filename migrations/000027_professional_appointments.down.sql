DROP TABLE public.match_appointments;
DROP TABLE public.staff_appointments;
DROP TABLE public.professional_profiles;
-- Disposable rehearsal only: production recovery uses a backup/forward fix.
UPDATE public.players p SET person_id=NULL FROM public.persons n WHERE n.legacy_player_id=p.id AND p.person_id=n.id;
UPDATE public.users u SET person_id=NULL FROM public.persons n WHERE n.legacy_user_id=u.id AND u.person_id=n.id;
DELETE FROM public.persons WHERE legacy_player_id IS NOT NULL OR legacy_user_id IS NOT NULL;
ALTER TABLE public.persons DROP COLUMN legacy_player_id;
ALTER TABLE public.persons DROP COLUMN legacy_user_id;
