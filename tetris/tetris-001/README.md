# Terminal Tetris

Run `npm start` from this directory. Use Node.js 18 or later and an interactive terminal at least 57 columns wide and 24 rows tall that supports ANSI color and Unicode. No dependencies need to be installed.

| Key | Action |
| --- | --- |
| ← / → | Move left or right |
| ↑ | Rotate |
| ↓ | Drop one row |
| Space | Drop all the way and lock the piece |
| R | Restart, including after game over |
| Q | Quit |

Fill a horizontal row to clear it and earn points. The game ends when a new piece can't enter the board.

Run `npm test` to check the game engine and renderer.
