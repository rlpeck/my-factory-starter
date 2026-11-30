# Tetris plan

Check a task off only after verifying that its deliverables are committed in this target's Git history. Uncommitted work and commits for other targets do not count.

- [ ] **Playable game.** Provide an `npm start` entry point and implement the falling-piece loop: movement, rotation, gravity and drops, collision, locking, line clearing, scoring, and game over. Provide keyboard controls and a clean exit that restores terminal settings.
- [ ] **Terminal display.** Render a colorful, non-ASCII board and show the score, controls, borders, and game-over message. Keep the entire rendered frame within 24 terminal rows during play and at game over; account for wrapping and redraws.
- [ ] **Verification.** Commit repeatable checks for core gameplay and for the full frame's row budget in both play and game-over states. From `tetris/tetris-002`, run the checks and smoke-test `npm start` in a 24-row terminal, including input, redraw, and exit.
