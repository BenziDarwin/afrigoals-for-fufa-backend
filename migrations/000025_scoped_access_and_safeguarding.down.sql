-- Disposable test rollback only. Production recovery must preserve consent/audit.
DROP TABLE public.access_audits;
DROP TABLE public.consent_records;
DROP TABLE public.safeguarding_relationships;
DROP TABLE public.role_grants;
