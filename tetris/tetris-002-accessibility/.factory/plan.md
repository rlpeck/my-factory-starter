# Terminal Tetris plan

Check a task off only after verifying that its implementation and tests are committed and present in this target at `HEAD`. Pending changes and work in sibling targets do not count.

- [ ] **Build and verify playable, color-accessible terminal Tetris.** Launch with `npm start`. Support gravity, keyboard movement and rotation, soft and hard drops, collision, locking, line clearing, scoring, game over, and quit. Restore terminal settings and cursor visibility on exit.
  - Render a colorful board with non-ASCII glyphs and show score, controls, and game-over status. Keep the entire display within 24 terminal rows during play and at game over; avoid wrapping or scrolling at the minimum supported size and show a compact resize prompt when the game cannot fit.
  - Make the board readable without hue: distinguish empty cells, occupied cells, active versus locked blocks, and boundaries between touching pieces with glyphs, patterns, outlines, or spacing. Keep controls, score, and game-over status explicit in text. Provide a way to view the monochrome rendering while keeping color by default.
  - Add repeatable tests for gameplay, monochrome cues (including touching pieces), and frame dimensions during play and at game over at the minimum supported size. Smoke-test `npm start` in a 24-row terminal, including keyboard input, redraw, and terminal restoration on quit.
