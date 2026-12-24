# Afrigoals development changelog

## 3 December 2026 — Phase 0 audit and planning

Task B00. Requirements MST-02/MST-17 and all 63 PDF IDs through the gap matrix. Priority P0. Status complete for source inventory and planning, with baseline execution results recorded in the test report.

### Deliverables

- AFRIGOALS_DEVELOPMENT_AUDIT.md — repository inventory, all source requirement IDs, classifications, gaps and priority corrections.
- AFRIGOALS_REQUIREMENTS.md — source authority, priority reconciliation, required fields, invariants and external decisions.
- AFRIGOALS_IMPLEMENTATION_PLAN.md — dependent implementation backlog, milestones, proposed migration sequence and 22-screen preview register.
- AFRIGOALS_DATABASE_SCHEMA.md — current entities and proposed additive extension model.
- AFRIGOALS_API_DOCUMENTATION.md — current endpoint families and explicitly proposed contracts.
- AFRIGOALS_ACCESS_CONTROL_MATRIX.md — target role, organisation, record, field and artifact policy.
- AFRIGOALS_TEST_REPORT.md — baseline results, verification limits and planned acceptance scenarios.
- AFRIGOALS_CHANGELOG.md — this task record.
- AFRIGOALS_DEPLOYMENT_GUIDE.md — staging, backup/recovery, approval and rollout procedures.

### Scope and database impact

The API branch is codex/academy-pilot-readiness. Existing frontend .claude/ and AI agent user edits are preserved. This change introduces documentation, with no production schema/data modifications or deployment. It does not mark planned academy features or UI previews as implemented.

### Dependencies and outstanding work

Confirm the proposed P0 implementation/migration scope, official competition configuration, rights/safeguarding policy owners and staffing capacity. Start B01/B02 academy foundations and B04 passport expansion with the B03 security dependencies. Continue B05–B09 through historical registration, referee/match traceability and four audience reports.

Source corrections F-01 through F-08 remain open. Baseline test passage does not resolve those findings. See the test report for current checks, known limitations and module acceptance cases. The target production date remains 1 January 2027, subject to readiness evidence and explicit deployment approval.

## Future module entry format

For each module add date/task, source requirement IDs, priority, status, actual files changed, migration identifiers, tests/evidence, access review, remaining issues, dependencies and acceptance outcome. A proposed schema/API or development preview must remain labelled as proposed until implemented and tested.


## 3 December 2026 — Academy, restricted passport and appointment implementation

B01/B02/B03/B04/B07 are in progress. Approved broader P0 scope is recorded in the requirements register. New backend modules are models/services/routes for academy, access, passport and professionals; schema migrations 24–27; scoped ownership/privacy middleware; isolated synthetic migration fixtures and integration suites. Frontend modules use existing DashboardLayout, cards, forms and buttons for academy setup, restricted passports, professional appointments and 22 explicitly synthetic development previews. Existing club-manager cards link to registration/education records.

The schema preserves legacy player IDs/UUIDs and links each existing identity to a separate Person without merging names. Existing league/club names cannot be claimed through public signup. Private GET responses are no-store; nested operational DOB/photo fields require private-player authority. Supplementary grants are scope/date checked and their creation/revocation is audited. Legacy primary assignment revocation requires reassignment and returns a conflict rather than falsely reporting loss of access. Analysts' performance/team report entry now requires a match assignment.

Verified so far: Go suite; synthetic foundation, grant, restricted-passport and professional-appointment integrations; frontend type checks; two academy browser tests and one restricted-passport browser test including 390px layout. Full final build/lint/regression and the remaining requirements are pending. No production migration, deployment, merge or AI-agent edits.


## 3 December 2026 — Admin competition catalogue and stakeholder onboarding

User-directed alignment of registration and dashboards. Migration 28 adds club/academy/international competition classification, explicit registration visibility, professional access requests and explicit fan/media match publications. Existing competitions start with registration closed until an administrator configures them. Existing account assignments are preserved.

Public signup now selects an admin-listed competition and existing team/academy. It never creates or claims a league or club by typed name. Coach, team manager, league manager, analyst and academy-administrator applicants start as fan accounts with pending access. Admin review validates the current competition/team relationship again and records an explicit scoped grant. Fans, journalists and scouts can create standard accounts directly. Legacy account roles and identifiers remain compatible. Navigation uses one shared role-to-dashboard mapping; refreshing account access synchronises the server navigation cookie after approval.

Implemented interfaces: competition catalogue/setup sequence, access review, fan, journalist, coach and academy-administrator dashboards, and explicit public-brief publication/withdrawal. Journalist exports contain only approved public/media fields; coaching data uses distributed reports for assigned teams. New audience roles cannot browse legacy operational directory endpoints. Coach performance and AI use existing shared report components and scope checks. Registration inputs wait for hydration, retain typed fields and stay busy through successful navigation.

Evidence: synthetic migration and permission integrations, full Go suite, scoped lint, nine Chrome browser tests including mobile journalist view. Final production build and full Node regression recorded separately when complete. No production deployment or remote migration was executed for this change. Full master backlog remains in progress; these dashboards do not mark all advanced stakeholder products complete.
