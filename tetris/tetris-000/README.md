# Terminal Tetris

Requires Node.js 18 or newer. No dependencies to install.

```sh
npm start
```

Use an interactive terminal at least **80 columns × 24 rows**. The 10×20 board,
score, level, borders and controls occupy exactly 24 rows. Narrower terminals
may wrap the controls. Redirected output prints one static snapshot and exits.

## Controls

| Key | Action |
| --- | --- |
| Left / Right | Move |
| Up | Rotate clockwise (no wall kicks) |
| Down | Soft drop one row |
| Space | Hard drop and lock |
| P | Pause / resume |
| R | Restart after game over |
| Q / Ctrl+C | Quit |

Fill horizontal rows to clear them. Clearing 1/2/3/4 rows at once awards
100/300/500/800 points. Every 10 cleared lines increases the level and fall
speed. Pieces lock when a downward step is blocked; a blocked spawn ends the
game. Quitting restores the cursor and the previous terminal screen.

## Tests

```sh
npm test
```

Tests cover all seven shapes, movement and rotation collisions, locking,
spawning, line clears and scoring, speed progression, pause, restart, game over,
and the 24-row rendered display.
