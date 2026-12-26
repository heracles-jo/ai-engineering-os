# What other builds wrote

Files of the state directory (`<state>/config/<scope id>/`) as other builds of the Worker wrote them, for `stored_test.go`. Each was written by that build's own code: its tree was checked out under a scratch directory, a driver was copied into its package (`context/evidence/P1-003J/xbuild/`), and the test binary of that build ran the scenario. Nothing here was edited by hand.

The scope ids, revision ids, commits, marks and file identities are those of the test PC of that run. They mean nothing anywhere else.

| Directory | Build | What |
|---|---|---|
| `main-b0eca3d/record-user.json`, `record-tenant.json` | main at `b0eca3d` (record version 2) | A PC at rest. The owner's own scope holds a file that was there before the Worker (held), a conflict, a proposal whose answer did not come, a file the Control Plane refused by name, and two changes the Worker has not seen. The shared scope holds a file changed here and a directory in the way of a file |
| `main-b0eca3d/journal-stopped.json` | main at `b0eca3d` (journal version 1) | The Worker stopped in the application of a revision that replaces `a.md`, removes `b.md`, changes `d/e.md` and makes `n/new.md`: `a.md` and `b.md` were done, `d/e.md` was about to be placed |
| `main-b0eca3d/journal-placed.json` | the same | The same application stopped after the last file was placed, before the record was written |
| `dev-86c0978/journal.json` | development build `86c0978` (journal version 2) | The same application, stopped in the middle. This Worker does not read the version |
| `dev-d02c806/` | development build `d02c806` (journal version 3, with a log) | The same. This Worker does not read the version |
| `dev-a47726a/`, `dev-ad319a7/` | development builds (journal version 4, no `root`, no `ways`) | The same |
| `dev-ea32584/` | development build (version 4 with `root`, no `ways`) | The same |
| `dev-851c537/` | development build (version 4 with `root` and `ways`, no `unproven`) | The same |
| `dev-9a1f65f/` | development build (version 4 with `unproven` in its form, before the record protocol of a directory level) | The same |

None of the development builds was released. They are here because machines that ran them (the two Macs of the measurements) may hold what they wrote.

(2026-12-27) This Worker writes journal version 5 (proposed, ADR-037) and refuses versions 2 to 4: `TestStoredAJournalThisWorkerDoesNotReadIsRefusedAndNothingIsWritten` puts the samples of versions 2, 3 and 4 before it. `dev-ad319a7`, `dev-ea32584` and `dev-851c537` are kept as they were written.
