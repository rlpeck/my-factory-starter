import { cells, WIDTH } from './game.js';

export const MIN_ROWS = 24;
export const MIN_COLS = 48;

// Indexed by same-piece connections: up, right, down, left (bits 1, 2, 4, 8).
const thin = '◇╵╶└╷│┌├╴┘─┴┐┤┬┼';
const thick = '◆╹╺┗╻┃┏┣╸┛━┻┓┫┳╋';
const hues = { I: 96, O: 93, T: 95, J: 94, L: 33, S: 92, Z: 91 };

export function canFit(cols, rows) {
  return cols >= MIN_COLS && rows >= MIN_ROWS;
}

export function render(game, { cols = MIN_COLS, rows = MIN_ROWS, color = true } = {}) {
  if (!canFit(cols, rows)) {
    const prompt = `Resize to ${MIN_COLS}x${MIN_ROWS} (Q: Quit)`;
    // Leave the last column free when possible; still show a cue in a 1-column terminal.
    return prompt.slice(0, Math.max(1, cols - 1));
  }
  const grid = game.board.map(row => row.slice());
  if (game.active) {
    const cell = { id: game.active.id, type: game.active.type, falling: true };
    for (const [x, y] of cells(game.active)) grid[y][x] = cell;
  }

  const body = grid.map((row, y) => '│' + row.map((cell, x) => {
    if (!cell) return ' · ';
    const same = (dx, dy) => grid[y + dy]?.[x + dx]?.id === cell.id;
    const mask = (same(0, -1) ? 1 : 0) | (same(1, 0) ? 2 : 0)
      | (same(0, 1) ? 4 : 0) | (same(-1, 0) ? 8 : 0);
    const stroke = cell.falling ? '─' : '━';
    const glyphs = cell.falling ? thin : thick;
    const tile = (mask & 8 ? stroke : ' ') + glyphs[mask] + (mask & 2 ? stroke : ' ');
    return color ? `\x1b[${hues[cell.type]}m${tile}\x1b[0m` : tile;
  }).join('') + '│');

  return [
    `Score: ${game.score}  M: ${color ? 'Mono' : 'Color'}  Q: Quit`,
    '┌' + '─'.repeat(WIDTH * 3) + '┐',
    ...body,
    '└' + '─'.repeat(WIDTH * 3) + '┘',
    game.gameOver ? 'Game over — Q: Quit' : '←/→ Move ↑ Rotate ↓ Soft drop Space Hard drop',
  ].join('\n');
}
