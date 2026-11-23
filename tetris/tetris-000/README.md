# Terminal Tetris

A colorful Unicode Tetris game with all seven tetrominoes, a next-piece preview, line clearing, and increasing speed.

## Run

Requires Node.js 18 or newer and npm. No dependencies need installing.

```sh
npm start
```

Use an interactive terminal with ANSI color/cursor support and a Unicode-capable monospace font. Allow at least **44 columns and 24 rows** at normal score sizes; the entire game, including pause and game-over messages, uses 23 printed rows plus the trailing newline. Narrow terminals may wrap the sidebar. Non-interactive input prints one frame and exits.

## Controls

| Key | Action |
| --- | --- |
| ← / → | Move left / right |
| ↑ | Rotate clockwise (with wall adjustments) |
| ↓ | Soft drop one row |
| Space | Hard drop and lock |
| P | Pause / resume |
| R | Restart (also during play or pause) |
| Q, Esc, Ctrl+C | Quit |

Completed rows award 100 / 300 / 500 / 800 points for 1 / 2 / 3 / 4 rows at once. Each ten cleared lines increases the level and falling speed. A blocked spawn ends the game; press R to play again. Quitting restores the cursor and terminal input mode.

## Tests

```sh
npm test
```

Uses Node's built-in test runner to check movement, rotation, collisions, locking, drops, scoring, speed, pause/restart/game over, and the 24-row display budget.
