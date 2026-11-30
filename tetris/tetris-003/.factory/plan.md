# Terminal Tetris plan

- [ ] Build the playable game and make `npm start` launch it from this target. Implement falling tetrominoes, movement and rotation, collision detection, locking, line clearing, scoring, and game-over detection. Provide keyboard controls and restore terminal input state on exit.
- [ ] Render a colorful, non-ASCII terminal display with a bordered board, score, control hints, and a game-over message. Use Unicode for the board and pieces and keep every game state within 24 terminal rows, including the game-over state.
- [ ] Add and run regression checks for movement and collision, line clearing and scoring, and game over. Verify `npm start` in a 24-row terminal, checking that the display fits during play and after game over and that quitting restores the terminal.

Verification: HEAD contains no files in this target, so no deliverables are verified as committed.
