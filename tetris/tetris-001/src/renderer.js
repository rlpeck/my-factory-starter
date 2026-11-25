import { HEIGHT, WIDTH, pieceCells } from './engine.js';

const colors = { I: 96, J: 94, L: 93, O: 33, S: 92, T: 95, Z: 91 };
const paint = (color, text) => `\x1b[${color}m${text}\x1b[0m`;
const controls = '←/→ Move  ↑ Rotate  ↓ Drop  Space Slam  R Restart  Q Quit';

export const FRAME_HEIGHT = HEIGHT + 4;
export const FRAME_WIDTH = Math.max(WIDTH * 2 + 2, controls.length);

// No trailing newline: writing the frame at the top of a 24-row terminal
// must not advance past its bottom row.
export function renderFrame({ board, active, score, gameOver }) {
  const activeCells = new Set((active ? pieceCells(active) : []).map(({ x, y }) => y * WIDTH + x));
  const edge = paint(90, '│');
  const rows = [paint(90, `┌${'─'.repeat(WIDTH * 2)}┐`)];
  for (let y = 0; y < HEIGHT; y++) {
    const cells = board[y].map((locked, x) => {
      const type = activeCells.has(y * WIDTH + x) ? active.type : locked;
      return type ? paint(colors[type], '██') : '  ';
    });
    rows.push(`${edge}${cells.join('')}${edge}`);
  }
  rows.push(paint(90, `└${'─'.repeat(WIDTH * 2)}┘`));
  rows.push(`Score: ${score}${gameOver ? `  ${paint(91, 'GAME OVER')}` : ''}`);
  rows.push(controls);
  return rows.join('\n');
}
