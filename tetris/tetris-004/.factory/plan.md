# Tetris implementation plan

- [x] Implement the game engine: spawn tetrominoes, apply gravity, handle movement, rotation and drops with collision checks, lock pieces, clear lines, update score, and detect game over. Add deterministic tests for these rules.
  - [x] Address the empty-target baseline from validation by adding the engine and deterministic tests; verified with `npm test` (6 passing).
- [x] Add the terminal game and `npm start` entry point: wire keyboard input and gravity to the engine, render the board and borders with colored Unicode glyphs, and show the score, controls, and game-over message within 24 rows. Redraw in place and restore terminal state on exit.
  - [x] Address validation: expose a terminal controller with an injected game, streams, and scheduler; verify dispatch, gravity cancellation, and terminal restoration with fakes (`npm test`, 12 passing).
- [x] Verify the shipped game: add regression tests for the Unicode and color rendering and the 24-row cap in both active and game-over states. Smoke-test `npm start` in a 24-row pseudo-terminal, checking startup, input, redraw without scrolling, and clean exit.
  - [x] Address validation: add rendering regression tests for active and game-over frames; verified with `npm test` (14 passing).
  - [x] Address validation: verify `npm start` in a 24-row pseudo-terminal with `python3 test/terminal-smoke.py`, covering startup, arrow-key input, redraw without scrolling, and clean exit with terminal restoration. Both verification files are committed at `0cd5f48`; reran `npm test` (14 passing) and the smoke test successfully from that HEAD.
