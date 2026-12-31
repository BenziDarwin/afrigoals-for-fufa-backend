# FUFA Academies League 2026 historical import

Verified facts are in `scripts/data/fufa_academies_2026.json`, with source URLs per record and a coverage note. Sources include FUFA's opening and continuation reports, the final report, Circular 1213, and dated matchday schedules/results from Voice of Bugerere.

Scope: 20 academy organisations and their own teams, one academy competition, one 2026 season, two regional groups, 26 fixture records, 16 known results, a confirmed 1-0 final winner. Remaining 10 fixtures retain published August schedules with NULL scores. Unknown kickoff times are explicitly flagged. Existing senior clubs are separate teams. No player profiles, event statistics, licence approval, consent documents or guessed season totals are generated.

The source reports born-2011/2012 eligibility and a maximum registered list of 25. Those facts are retained in the manifest and season metadata. The age-category record uses a birth-year label, not a guessed age cutoff. Full competition_entries require an approved rules version including match duration and starting squad size; these are not fabricated by this import.

Scoring: 3/1/0 plus one bonus point for a win by 2+ goals, as reported by FUFA and the second-round preview. Public season tables apply that rule to imported results only. Published finalist totals contain arithmetic discrepancies and are excluded. Tables are explicitly labelled partial, not official final standings.

Group round-number buckets order the imported batches; they are not asserted official matchdays. Fixtures held at central venues use the reporting order for the nominal home/away labels where no official home/away allocation is available. A published schedule is not proof of actual kickoff or completion.

Before import, apply migration 000036 via the existing migration runner. Use a direct PostgreSQL connection for session advisory locks if the connection pool rejects the runner. No `force` operation is necessary or appropriate for this import.

Validate without database access:

    python scripts/import_fufa_academies_2026.py
    python scripts/test_import_fufa_academies_2026.py

Apply using an existing platform-administrator ID for creation/audit ownership:

    python scripts/import_fufa_academies_2026.py --apply --actor-id <administrator-id>

The command uses DATABASE_URL or the repository .env without logging credentials, wraps writes in one transaction, obtains an import lock, rejects duplicate identities or conflicting scores, and never overwrites existing match results. Rerunning the identical manifest verifies/reuses the records. Altered manifests require explicit review; a changed existing season payload is rejected. Registration stays closed; no manager assignment is changed.

Access: Admin → Competition catalogue / Academies; public Matches → View Competition → 2026 season. Restart the API and deploy the frontend updates to show the coverage/source note, correct bonus points and unknown kickoff labels.

Applied to the configured database: migration 36 clean; league ID 6; season ID 2. Import rerun reused the same records and counts (26 fixtures / 16 results). Public season URL: /competitions/seasons/2.
