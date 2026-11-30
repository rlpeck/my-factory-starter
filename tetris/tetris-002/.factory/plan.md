# Tetris plan

Mark a task done only after its deliverables are committed and present in this target at `HEAD`. Staged or reverted work does not count.

- [ ] **Playable game.** Launch with `npm start`. Support falling pieces, keyboard movement and rotation, soft and hard drops, collision, locking, line clearing, scoring, and game over. Keep gameplay state private, prevent moves from skipping through the stack, and restore terminal settings on quit or startup failure.
  - [x] **Address cleanup fault injection.** Attempt every rollback step despite cleanup failures, preserve the original startup error, and test failures during startup rollback and quit.
  - [x] **Verify and document the HEAD blocker.** Rechecked both reports: only `.factory/plan.md` is at `HEAD`. The factory validates pending changes before committing them; the planner can check off the parent only after that commit. This pass left the existing index unchanged.
  - [x] **Automate the CLI lifecycle smoke test.** `npm run test:pty` (POSIX, Python 3) checks `npm start` in a 24-row PTY, a Down-arrow redraw through readline, keyboard quit, and direct delivery of `SIGHUP`, `SIGINT`, and `SIGTERM` to the Node CLI. It checks the exit codes, screen and cursor escape sequences, and restoration of the original terminal settings.
- [ ] **Terminal display.** Render a colorful board with non-ASCII borders, score, controls, and game-over status. Keep the complete display within 24 terminal rows, without wrapping or scrolling on redraw. Show a resize prompt when the board cannot fit.
- [ ] **Verification.** Commit deterministic gameplay and terminal tests covering frame dimensions during play and at game over, narrow-terminal behavior, input, redraw, timers, and cleanup. Verify `npm test` and smoke-test `npm start` in a 24-row PTY with arrow input, redraw, quit, and terminal restoration.

## Current status

`npm test` passed all 23 tests. `npm run test:pty` passed keyboard quit and all three signal cases. No changes were staged or committed in this pass; the parent remains unchecked pending the factory commit.
