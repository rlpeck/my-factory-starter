# Terminal Tetris plan

- [x] **1. Implement the Tetris game rules.** Add a 10-column, 20-row playfield and all seven tetrominoes. Support timed gravity, horizontal movement, rotation, soft and hard drop, locking, row clearing, scoring, and game over when a new piece cannot spawn. Add deterministic tests for collision, rotation, drops, row clearing, scoring, and spawn failure.
  - [x] Address the initial validator baseline (all tasks pending and no committed game files or npm manifest) for this task: add and verify the game rules in the working tree. The npm manifest belongs to task 2, and commits are handled by the factory.
- [x] **2. Build the terminal interface and npm entry point.** Make `npm start` launch the game. Draw pieces in distinct ANSI colors with Unicode glyphs and borders. Display the score, controls, and game-over/restart prompt. Use a layout of 20 playfield rows, two border rows, one score/status row, and one controls row; replace status text rather than appending rows at game over. Prevent line wrapping by checking terminal width, and restore input mode and cursor visibility on exit.
  - [x] Address the validator finding for task 2: add the missing npm entry point and terminal interface, and check the renderer's 24-row layout.
  - [x] Address the validator finding for task 2: extract an injectable terminal controller and unit-test key dispatch, restart, resize-paused gravity, and terminal restoration on quit.
- [x] **3. Verify the full terminal experience.** Use a 24-row pseudo-terminal to exercise `npm start`, gameplay input, game over, restart, and quit. Check that frames do not wrap or exceed 24 visible rows and that ANSI colors and Unicode glyphs appear. Document how to start, play, quit, and run the checks.
  - [x] Address the task 3 validator finding: verify gameplay, game over, restart, and quit in a 24-row pseudo-terminal, and document play and verification commands.

## Verification status

At initial review, HEAD (`13d16a6`) contained no committed game files or npm manifest. At HEAD `bb9a59d`, `src/game.cjs` and `test/game.test.cjs` are committed and match the tested working-tree files. The rules cover task 1, and `node --test test/game.test.cjs` passed all 8 tests. At that review, HEAD had no npm manifest, terminal interface, or end-to-end verification documentation.

Task 2 work adds `package.json`, `src/terminal.cjs`, and `test/terminal.test.cjs`. `npm test` passed all 12 tests, including the 24-row renderer checks. An 80×24 pseudo-terminal smoke check passed for `npm start`, Q to quit, and restoration of terminal input mode, cursor visibility, and the original screen. Full gameplay verification and documentation remain for task 3.

At HEAD `67503e2`, the npm manifest, terminal interface, renderer tests, and controller tests are committed and match the working tree. `npm test` passed all 16 tests. `test/terminal-controller.test.cjs` uses fake streams, clock, scheduler, and game factory to verify key dispatch, restart, resize-paused gravity, and restoration on quit without launching the CLI. Task 3 verification was still pending at that HEAD.

Task 3 adds `README.md` and `test/terminal-pty.py`. `npm test` passed all 16 tests. `python3 test/terminal-pty.py` passed in a 45×24 POSIX pseudo-terminal (including 12 consecutive runs): it exercised `npm start`, gravity, movement, rotation, both drops, game over, restart, and Q to quit. It verified ANSI-colored Unicode frames fit without wrapping and checked the alternate screen and cursor cleanup sequences, restored terminal modes, and zero exit status. `git diff --check` passed.

At HEAD `6e9a5e2`, `README.md` and `test/terminal-pty.py` are committed, and all product files match HEAD. The README documents launch, gameplay, quit, and verification. Re-ran `npm test` (16 passed) and `python3 test/terminal-pty.py` (passed at 45×24). All three tasks are complete.
