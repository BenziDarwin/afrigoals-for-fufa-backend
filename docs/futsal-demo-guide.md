# Futsal demo and account setup

The configured database contains Demo Afrigoals Futsal League (league 11). All team and player names begin with Demo; match statistics are fictional and imported as source IMPORT. The existing real academy records and academy manager assignment were not changed.

## Demo content

- Four clubs: Demo Kampala Futsal, Demo Entebbe Futsal, Demo Wakiso Futsal and Demo Jinja Futsal.
- Forty fictional adult players (ten per club), five starters and five substitutes per match, with captains.
- Six fixtures: three completed results and three upcoming fixtures.
- Ninety-eight sample events: 48 passes, 36 shot tags and 14 goals, with participants and locations. No fake match video or evidence clips were created.
- Three clearly labelled demo result summaries are published for the public/stakeholder views.
- Seven scoped test accounts. All were verified against the requested initial password `12345678`. Gmail addresses are Afrigoals usernames; Gmail inboxes were not created and no email was sent.

## Logins

| Role | Username |
| --- | --- |
| League manager | demofutsalleague@gmail.com |
| Kampala club manager | demokampalafutsal@gmail.com |
| Entebbe club manager | demoentebbefutsal@gmail.com |
| Wakiso club manager | demowakisofutsal@gmail.com |
| Jinja club manager | demojinjafutsal@gmail.com |
| Assigned analyst | demofutsalanalyst@gmail.com |
| Kampala coach | demofutsalcoach@gmail.com |

See futsal-demo-accounts.csv for the downloadable account list.

## Where to look

Public: `/matches?category=futsal` or `/competitions/11`. Choose Fixtures, Table or the recorded match to see its lineups and event statistics.

League manager: My League, Clubs, Fixtures and Account requests. Club manager: Players and Matches. Analyst: assigned demo matches and their existing analysis/report screens. Coach: only its assigned team and reports distributed to that team; this seed does not invent approved private reports.

Dashboards retain the existing role routes and shared application. The server supplies an approved dashboard_scope with discipline, competition and team. Futsal accounts show a Futsal workspace context and their exact team/league; changing a URL or signup preference grants no new authority.

## Correct account creation flow

1. A platform administrator lists a competition and enables signup. Football/Futsal, club/academy/international and league/knockout remain independent settings.
2. The league manager creates a club, chooses its playing discipline and joins it to the matching competition. A league manager can create/join teams only within their own league. Creation and league membership are saved atomically.
3. At `/register?discipline=futsal&role=club_manager`, enter account details, choose a role, then select Futsal → the available competition → its registered team. Coach and analyst accounts use the same catalogue flow; analysts select the competition rather than a team.
4. A professional signup starts as a fan with a pending access request. Club names and league names are not accepted as automatic ownership claims. Wrong-discipline and non-member teams are rejected server-side.
5. League managers approve club-manager, coach and analyst requests only for their own league through Account requests. League-manager access itself requires a platform administrator. Platform administrators retain the existing review centre.
6. After approval, use Refresh approved dashboard access or sign in again. The server-assigned role and team/league determine the dashboard. Football and academy accounts keep their existing assignments.

## Activation and validation

Restart the existing API process (`go run main.go`) and refresh the website to load the newly wired signup/catalogue and approval routes. No migration after version 37 is required for this iteration.

`python scripts/seed_futsal_demo.py` is dry-run only. Applying requires --apply, an administrator --actor-id and AFRIGOALS_DEMO_PASSWORD. Stable UUIDs make the seed repeatable. Existing demo accounts, passwords and edited records are preserved; identity conflicts abort the transaction. The script does not delete or overwrite real competition records.

Stored-data verification confirmed 4 teams, 40 players, 6 fixtures, 3 results, 98 events, 3 demo publications and 7 valid password hashes. All 56 imported real academy players remain unchanged. Four Python seed tests check identities, result/event consistency, participants and additive SQL. Registration and approval are verified with an opt-in transaction that rolls back test accounts and clubs.


Final account-flow verification passed: anonymous futsal catalogue/team selection, atomic manager-owned club creation, pending professional signup, rejection of a football/futsal mismatch, 403 for a foreign league reviewer, successful own-league approval, correct futsal login context, and refusal to let a league manager approve league-manager authority. Synthetic test accounts and clubs were rolled back. The main backend test suite passes; TypeScript and the frontend competition/rule tests pass. Browser screenshot verification remains unavailable because the browser tools cannot initialize in this session.
