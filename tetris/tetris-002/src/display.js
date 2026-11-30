import { cells, WIDTH } from './game.js';

// Basic frame for playing the game; terminal styling belongs here, not in Game.
export function frame(game) {
  const grid = game.board.map((row) => [...row]);
  if (!game.over) {
    for (const [x, y] of cells(game.active)) grid[y][x] = game.active.kind;
  }
  const border = '+'.padEnd(WIDTH * 2 + 1, '-') + '+';
  return [
    `${game.over ? 'Game over | ' : ''}Score: ${game.score}`,
    border,
    ...grid.map((row) => `|${row.map((kind) => kind ? '[]' : '  ').join('')}|`),
    border,
    'Arrows: move/rotate/drop  Space: hard drop  Q: quit',
  ].join('\r\n');
}
