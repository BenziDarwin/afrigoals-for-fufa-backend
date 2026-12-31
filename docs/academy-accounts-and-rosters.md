# Academy accounts and historical rosters

The configured database now has 20 academy team-manager accounts, each with its own club assignment under FUFA Academies League. The existing league manager remains leaguemanager@gmail.com. Account usernames are lowercase full team names with spaces and punctuation removed, followed by @gmail.com. These are Afrigoals login identifiers; this operation does not create Gmail mailboxes or send email.

The initial password is the user-requested `12345678`, stored as an individual bcrypt hash for each newly provisioned account. The import preserves existing accounts and credentials, rejects email/scope conflicts, and writes scoped grants and audit records. Use a new password when handing accounts to team staff through Settings.

See [account list and coverage](academy-team-accounts.csv) and [player roster](academy-player-roster.csv).

Sign in through the existing Staff / Club Sign In flow. Open Players to review the squad. Open Matches and the match formation/lineup action to choose the starting players, formation and substitutes. The analyst continues to use the existing assigned-match lineup controls. No schema migration or API restart is required for these data additions.

56 sourced player records were added across 15 academies. Rays of Grace has its published 20-player traveling squad, with reported positions. Other academies have partial records only; five still have no verified named players. All passports remain unverified, with source URLs and spelling variants retained for review. The source ledger is scripts/data/fufa_academies_2026_players.json.

No player shirt numbers, birth dates, nationality, photos, starting XI or substitute designations were invented. Unknown values are left empty. Goalscorer and youth-national-team articles establish reported historical affiliation, not the starting XI for an individual match or current federation registration. The academy season is historical; confirm registration before using it for a new season.

To complete all match lineups, obtain each academy's official squad register (name, position, shirt number and birth date where available) and the relevant match team sheets (starting XI and substitutes). Uploading those records will allow the remaining players and match selections to be imported accurately.

Import: `python scripts/import_academy_accounts_players.py` validates without writing. Applying requires `--apply --actor-id <administrator>` and the AFRIGOALS_ACADEMY_PASSWORD environment variable. It uses the existing DATABASE_URL without printing credentials. Re-running does not overwrite player records or infer match lineups.

Validation: five importer tests passed. All 20 password hashes and team assignments were verified in the database. An actual API login for raysofgraceacademy@gmail.com succeeded as club_manager for club 196; its own-club player endpoint returned 20 players.
