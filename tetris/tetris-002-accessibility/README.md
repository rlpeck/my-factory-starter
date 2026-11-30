# Terminal Tetris

Run `npm start` with Node.js 18 or later in a UTF-8 terminal at least **48 columns × 24 rows**. The layout requires the terminal to render East Asian Ambiguous characters (including box-drawing glyphs, dots, and arrows) as **one display column**. If your terminal renders ambiguous characters as double-width, switch its ambiguous-width setting to narrow; widening the window alone may not keep the board aligned. If the window gets smaller than 48 × 24, the game pauses until it fits again.

- **← / →** move, **↑** rotates, **↓** soft drops, and **Space** hard drops.
- **M** toggles monochrome; set `NO_COLOR=1` to start in monochrome. Color is on by default.
- **Q** or **Ctrl+C** quits, including at game over.

Dots mark empty cells. Thin strokes mark the falling piece; thick strokes mark locked pieces. Strokes connect only within a piece, so touching pieces remain distinguishable even if they are the same shape and color.

Run `npm ci` once to install the test dependency, then run `npm test` for deterministic gameplay and rendering checks.
