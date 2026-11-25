# Terminal Tetris plan

- [ ] Set up a Node.js project with `npm start` and `npm test`. Implement and unit-test the game engine: a 10×20 board, seven tetrominoes with a shuffled bag, movement and rotation with collision checks, gravity and drops, piece locking, line clears, scoring, and game over. Keep terminal I/O out of the engine.
- [ ] Implement a renderer with colorful Unicode blocks and borders, a score and controls, and an in-place game-over message. Test that both active and game-over frames fit within 24 terminal rows (20 board rows, two border rows, and two status/control rows).
- [ ] Wire up the playable terminal session with timed gravity, keyboard movement/rotation/drops, restart and quit. Restore terminal state on exit; handle undersized terminals without drawing a scrolling board.
- [ ] Document how to launch and play. Run `npm test` and smoke-test `npm start` in a 24-row terminal, checking keyboard input, frame height, and clean exit.
