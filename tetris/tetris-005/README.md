# Terminal Tetris

Run `npm start` in an interactive terminal with ANSI color, Unicode support, and at least **45 columns × 24 rows**. No package installation is required. If the window is too small, the game pauses until you resize it.

| Key | Action |
| --- | --- |
| ← / → | Move left or right |
| ↑ | Rotate clockwise |
| ↓ | Soft drop one row |
| Space | Hard drop and lock the piece |
| R | Restart after game over |
| Q | Quit |

Pieces fall automatically. Fill a horizontal row to clear it and earn points. Soft and hard drops also earn points. The game ends when the next piece cannot spawn.

## Checks

```sh
npm test
python3 test/terminal-pty.py
```

`npm test` covers the rules, renderer, and terminal controller. The second command requires Python 3 on a POSIX system and drives `npm start` in a 45-column, 24-row pseudo-terminal. It checks gravity, arrow and space input, game over, restart, and quit; it also checks frame dimensions, ANSI-colored Unicode output, and terminal restoration on exit.
