# Terminal Tetris plan

- [ ] Build the playable game and make `npm start` launch it from this target. Implement falling tetrominoes, movement and rotation, collision detection, locking, line clearing, scoring, and game-over detection. Provide keyboard controls and restore terminal input state on exit.
  - [x] Separate the CLI from an importable session controller with injectable streams, scheduler, and signal source; test key dispatch and terminal restoration on quit or signal.
  - [x] Detach session key decoding on teardown and verify that the injected input's original listeners are preserved.
- [ ] Render a colorful, non-ASCII terminal display with a bordered board, score, control hints, and a game-over message. Use Unicode for the board and pieces and keep every game state within 24 terminal rows, including the game-over state.
- [ ] Add and run regression checks for movement and collision, line clearing and scoring, and game over. Verify `npm start` in a 24-row terminal, checking that the display fits during play and after game over and that quitting restores the terminal.

Verification: HEAD (`34e0262`) contains only this plan in the target. No game, renderer, or regression checks are committed; all tasks remain open.
