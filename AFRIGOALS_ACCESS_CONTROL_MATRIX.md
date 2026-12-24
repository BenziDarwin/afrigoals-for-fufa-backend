# Afrigoals access control matrix

Proposed pilot policy, 3 December 2026. Existing source currently implements five single-role values and partial ownership checks. This matrix is an implementation target, not a claim that new roles or safeguards are active.

## Policy model

A request needs a valid account, an approved effective role grant, the relevant organisation/record relationship and the permission for the requested fields/action. Publication, consent, rights and subscription checks apply in addition. A subscription does not grant ownership or expand a role. Frontend navigation cookies are presentation state only.

One Person may have several professional profiles and account roles. Multiple grants must not leak data across organisations. Keep the existing role values as compatibility projections while introducing approved scoped grants. Reject self-assignment of privileged authority over an existing organisation. Expired/revoked grants and relationships are re-evaluated on each protected request.

## Role and scope matrix

| Role | Scope | Permitted reads | Permitted changes | Sensitive information and approval |
| --- | --- | --- | --- | --- |
| Fan | Published audience | Approved fixtures/results/standings/summaries and redacted profiles | Own account preferences | No exact child DOB, school, guardian contacts, medical data or private media |
| Journalist/media | Approved media grant | Published statistics/key events and authorised media reports | Own account/export requests | Rights-approved exports only, access audited |
| Scout | Authorised discovery/player grants | Approved passport/evidence and permitted discovery filters | Own shortlist and adult-routed enquiries | No direct minor contact or restricted school/guardian data |
| Coach | Dated team appointment | Own team/player reports and permitted published opposition statistics | Assigned development records within role | Own-team private report only; sensitive fields need an explicit purpose/permission |
| Academy administrator | Verified academy membership | Own academy squads, registrations and authorised staff records | Own organisation/team registrations and staff proposals | Restricted child information only for authorised operational purposes |
| Club administrator | Verified club membership | Own club/team registrations and reports | Own club records within grant | No access to another club's confidential report or child records |
| Player | Verified self link | Own permitted passport, history and notices | Proposed changes to permitted self fields | Identity/eligibility edits need review; account status does not grant another player's data |
| Parent/guardian | Verified effective ward link | Ward's permitted records and consent notices | Purpose-specific consent and approved ward requests | Verification and scope required; no access to other wards |
| Representative/agent | Verified effective representation | Explicitly authorised player/professional records | Permitted representation/enquiry requests | Licence and authority evidence where applicable; no assumed guardianship |
| Referee | Verified professional/self link and appointments | Own professional profile, assigned matches and approved history | Permitted profile updates/availability requests | Cannot approve own disputed attribution or inspect unrestricted assessment records |
| Referee assessor | Explicit assessment appointment | Assigned official/match evidence and restricted assessments | Evidence-backed assigned assessment | Need assessor grant and record assignment; no automated competence/bias claims |
| FUFA administrator | Explicit institutional/competition grant | Institutional aggregates and approved registration/appointment records | Only explicitly delegated institutional approvals | No global child PII or platform-superuser authority by default |
| Afrigoals analyst | Approved assigned match/competition scope | Assigned squads, source footage and working analysis | Tag/correct events and submit reports | No organisation ownership or self-publication from analyst role alone |
| Quality assurance officer | Assigned review scope | Working/approved evidence for assigned matches | Verify/correct through revisions and approve within authority | Review and sensitive evidence access audited |
| Super administrator | Explicit platform grant | Platform administration and authorised operational records | Grant/revoke scoped roles and configuration | Sensitive data access needs operational purpose and audit; deployment authority remains explicit |

Legacy mappings require review. afrigoals_admin maps to platform administration, league to scoped competition administration, club_manager to scoped club/team management, data_analyst to analyst and scout to scout. Retain API compatibility while preventing new role values from being treated as hierarchical superusers accidentally.

## Field and artifact classification

| Information | Default | Additional conditions |
| --- | --- | --- |
| Permanent display ID, approved name/team/category | Restricted until approved for the audience | Publication purpose/consent and approved identity fields |
| Exact DOB and identity evidence | Restricted | Explicit registration/verification purpose and authorised role |
| Child school/institution, school team and locations | Restricted | Authorised education/safeguarding purpose, never an unrestricted profile association |
| Guardian contacts, home address, personal contact | Restricted | Verified adult relationship and specific operational need |
| Medical, injury and fitness details | Restricted | Only introduce justified data collection with specialist policy; detailed collection deferred |
| Representative licence and verification evidence | Restricted | Delegated verification/representation purpose |
| Footage, profile photos and clips | Restricted pending rights/publication approval | Consent/rights, record permission and controlled storage/download |
| Draft analysis, QA corrections and private reports | Restricted to responsible roles/recipient | Current assignment and appropriate review state |
| Published match aggregates | Audience-approved | Verified revision and redacted source projection |
| Audit and assessment records | Restricted | Explicit audit/assessment grant and record scope |

Unknown age or missing consent is not permission to publish. Restrict sensitive fields until the necessary authorisation is established. Avoid full model serialisation and check nested associations, AI contexts and exports as well as primary endpoints.

## Mandatory permission scenarios

1. A public applicant cannot become an existing academy/club/league manager merely by entering its name.
2. A valid coach in organisation A cannot retrieve organisation B's private team report by changing a URL, body recipient or export ID.
3. A multi-role account cannot use a media subscription to bypass its player/organisation restrictions.
4. Exact DOB, school and guardian contacts are absent from fan/scout/media JSON, nested player objects, PDFs, CSVs and AI prompts without a specific grant.
5. A minor recruitment enquiry reaches a verified authorised adult/institution and does not reveal a child's direct contact.
6. A revoked guardian/representative/staff grant loses access despite an otherwise valid session token.
7. Analyst edits cannot replace an approved snapshot without a reviewed revision. QA cannot grant themselves organisation ownership.
8. A referee cannot assign a CV tracking number as permanent identity or approve their own assessment by changing request fields.
9. Sensitive media/model artifact URLs cannot bypass the same authorisation enforced by the report API.
10. Subscription expiry removes premium entitlement while preserving permanent player identity and historical records.

Automate these against synthetic records and test both positive and negative paths. Current source tests cover only part of this target matrix. SEC-01/02/03/05 and ACC-05/06 remain open until implementation and evidence exist.


## Implemented audience/onboarding boundary

New fan and media accounts can use their own account/authentication endpoints, own access requests and explicit dashboard/publication projections. They cannot browse legacy operational league, player, match or media-directory endpoints. Coaches additionally enter the match-workspace family, whose match-assignment/recipient checks deny raw footage and other-team evidence. Their dashboard selects only live coaching grants and distributed own-team reports. Academy managers require an explicit organisation grant to list/create squads; competition managers retain category/entry control.

A requested professional role does not confer authority. Administrator approval is an audited transaction that revalidates the target competition/category and team/academy membership. Existing primary club/league compatibility assignments still require account reassignment before their primary grant can be revoked; the API returns a conflict rather than falsely claiming their access has ended. Broader consent, publication-artifact and specialist-account safeguards remain open in the audit.
