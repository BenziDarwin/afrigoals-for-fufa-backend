# Afrigoals requirements register

Baseline 3 December 2026. Target readiness 1 January 2027.

## Source authority and scope

The primary source is the twelve-page Academy League Development Requirements PDF, version 1.0, dated 3 December 2026. The master instruction supplied in this chat adds detail. The PDF explicitly describes proposed internal requirements and unconfirmed FUFA dependencies. Official rules, rights, scope and acceptance targets need the responsible owners' confirmation before production configuration.

The [audit matrix](AFRIGOALS_DEVELOPMENT_AUDIT.md) is the canonical register for all 63 source IDs, their source priority, implementation classification, evidence, gaps and dependencies. MST-01 through MST-17 identify master-only obligations. Task and test records must reference these IDs. Source priorities are retained so later scope changes remain visible.

The user confirmed the master’s broader P0 scope in this chat on 3 December 2026. The implementation treatment below is approved scope. Production deployment and production merge approval remain separate.

## Priority reconciliation

| Source area | PDF priority | Master instruction | Implementation treatment |
| --- | --- | --- | --- |
| PLY-03 Physical attributes | P1 | Expanded passport P0 includes foot, height, weight and district | Include optional sourced fields in the first passport tranche |
| PLY-05 Educational history | P1 | Expanded passport P0 includes level, scholarship and history | Include restricted education records in first passport tranche |
| PLY-07 Representation | P1 | Expanded passport P0 includes optional representatives, licences and dates | Include basic optional records and safeguarding policy in first tranche |
| PLY-09 Portfolio and honours | P1 | Passport P0 includes achievements/video and existing AI evidence | Reuse existing portfolio, add basic honours, defer advanced comparisons |
| ACC-06 Additional accounts | P1 | All listed role types and multi-role authorisation are P0 | Support role grants/scopes in P0, deliver specialist dashboard depth later |
| REF-05 Official statistics | P1 | Referee module P0 includes supported fouls/offsides/timestamps | Implement verified basic attribution, defer advanced assessment |
| MAT-05 Optional officials | P1 | P0 traceability includes configured commissioner/assessor | Support appointment records in P0, defer advanced assessment interface |
| ANA-05/07/08 Advanced cameras/AI | P1/P2/P3 | Camera installation and advanced tracking are not launch prerequisites | Defer new advanced processing, preserve current supported features |
| ACC-08/09 Commercial access | P1/P2 | Manual subscription access P1, payments future | Manual entitlements first, no payment dependency for January |

## Passport fields and acceptance

| Group | Required information | Requirement IDs |
| --- | --- | --- |
| Personal | Permanent Afrigoals ID, optional federation ID, full registered name, photo, DOB, nationality, gender, district/region, registration and identity verification status/source | PLY-01, PLY-03, DAT-02 |
| Football | Current academy/club/team/category, primary and secondary positions, preferred foot, dated height/weight, shirt number, joining date, previous clubs, registrations, performance, honours, portfolio and existing AI insights | PLY-02, PLY-03, PLY-08, PLY-09 |
| Education | Current and previous institutions, school region, level, school team, scholarship where applicable and effective-dated history | PLY-04, PLY-05, MST-04 |
| Management | Academy manager, team manager, head coach, optional development coach, verified guardian, optional representative/agent, licence information, verification and commencement/expiry history | PLY-06, PLY-07, MST-05 |
| Interface | Overview, personal, football, education, management/representation, performance, transfers, career, video, achievements and verification | MST-03 |

School membership is independent of academy membership. A representative is optional. Exact DOB, school, guardian contacts and sensitive records use restricted projections. Verification of identity, consent, report publication and official federation registration approval are separate states.

## Historical and match invariants

- Preserve Player.ID and UUID through club, academy, school, age-category and national-team changes.
- Retain every previous registration and recorded performance observation. Do not automatically merge people by name or DOB.
- Record age promotion separately from an inter-organisation transfer. Represent a loan's parent relationship and dates separately.
- Match lineups retain the actual team, shirt, position and participant identities. Staff and officials reflect the match date.
- Historical corrections require attributable revisions. Changing a current affiliation cannot silently rewrite past events.
- Keep federation references, permanent identity, match shirts and inference track IDs distinct.
- Rules are configurable and versioned. Unknown official rules must remain unconfigured until confirmed.

## Stakeholder products

| Audience | Required P0 report | Access boundary |
| --- | --- | --- |
| Fan | Fixtures, results, standings, approved profile fields and match summary | Published redacted projection |
| Media | Verified key events, statistics and downloadable post-match report | Approved media fields, export permission and rights |
| Scout | Authorised discovery by age/category/position/academy, participation and history | Approved profile/evidence grants and adult intermediary for minors |
| Coach | Own-team/player performance, participation and existing AI Coach Insights | Effective team appointment and recipient-specific approved reports |

All four use one verified match revision and the existing metrics/report engine. A subscription can enable a feature only after record authorisation succeeds. Unavailable statistics remain unavailable. Advanced predictions require independently validated supporting data.

## Referee requirements

REF-01 through REF-05 require permanent profile identity, optional federation reference, qualifications, classification/status, configurable match appointments and verified decision attribution. Record the decision official separately from the official communicating or recording it. Match counts and event rates need role-specific denominators and evidence coverage. Card/foul rates cannot establish decision accuracy, competence or bias.

## Safeguarding and external decisions

The responsible project/FUFA owners must confirm official age categories/cutoff dates, formats, fixtures, venues, registration identifiers, qualification categories, approval responsibilities, media access and permitted data uses. The safeguarding owner must confirm consent purposes, public profile/photo rules, retention periods, guardian verification and recruitment intermediaries. Engineering must implement these as recorded configuration and permissions rather than invent legal or federation approval.

The PDF proposes at least 95% independently reviewed precision and recall for core events, full assigned-match coverage, 24-hour report turnaround, four report categories plus FUFA output, 99% availability and 80% positive feedback. These are proposed targets with unverified achievement. Agree sampling, denominators and measurement periods before adopting them as commitments.

## Delivery evidence

Each task records its ID, requirements, priority, dependencies, status, changed files, database changes, tests, remaining issues and acceptance criteria in the implementation plan/changelog/test report. A feature is complete only after its backend, UI where required, permissions, migration and regression checks pass. Source inspection and development previews do not establish operational integration.
