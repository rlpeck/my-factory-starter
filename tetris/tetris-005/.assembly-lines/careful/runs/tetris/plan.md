# Terminal Tetris plan

- [x] **1. Implement the Tetris game rules.** Add a 10-column, 20-row playfield and all seven tetrominoes. Support timed gravity, horizontal movement, rotation, soft and hard drop, locking, row clearing, scoring, and game over when a new piece cannot spawn. Add deterministic tests for collision, rotation, drops, row clearing, scoring, and spawn failure.
  - [x] Address the initial validator baseline (all tasks pending and no committed game files or npm manifest) for this task: add and verify the game rules in the working tree. The npm manifest belongs to task 2, and commits are handled by the factory.
- [ ] **2. Build the terminal interface and npm entry point.** Make `npm start` launch the game. Draw pieces in distinct ANSI colors with Unicode glyphs and borders. Display the score, controls, and game-over/restart prompt. Use a layout of 20 playfield rows, two border rows, one score/status row, and one controls row; replace status text rather than appending rows at game over. Prevent line wrapping by checking terminal width, and restore input mode and cursor visibility on exit.
- [ ] **3. Verify the full terminal experience.** Use a 24-row pseudo-terminal to exercise `npm start`, gameplay input, game over, restart, and quit. Check that frames do not wrap or exceed 24 visible rows and that ANSI colors and Unicode glyphs appear. Document how to start, play, quit, and run the checks.

## Verification status

At initial review, HEAD (`13d16a6`) contained no committed game files or npm manifest. At HEAD `bb9a59d`, `src/game.cjs` and `test/game.test.cjs` are committed and match the tested working-tree files. The rules cover task 1, and `node --test test/game.test.cjs` passed all 8 tests. Tasks 2 and 3 remain pending: HEAD has no npm manifest, terminal interface, or end-to-end verification documentation.
