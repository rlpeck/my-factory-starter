import { TETROMINOES } from './pieces.js';

const cyan = '\x1b[96m';
const yellow = '\x1b[93m';
const dim = '\x1b[2m';
const reset = '\x1b[0m';

export function renderBoard(piece = null, board = [], { score = 0, lines = 0, nextPiece = null, paused = false, stopped = false } = {}) {
  const preview = Array.from({ length: 2 }, (_, y) =>
    Array.from({ length: 4 }, (_, x) =>
      nextPiece?.cells.some(([cx, cy]) => cx === x && cy === y)
        ? `${TETROMINOES[nextPiece.type].color}██${reset}` : '  '
    ).join(''));
  const sidebar = [
    `${yellow}Score: ${score}${reset}`,
    `Lines: ${lines}`,
    '',
    'Controls',
    '← / →: move',
    '↓: soft drop',
    '↑: rotate',
    'Space: hard drop',
    'Q / Esc: quit',
    'Ctrl+C: quit',
    '',
    `Level: ${Math.floor(lines / 10) + 1}`,
    `Next: ${nextPiece?.type ?? '—'}`,
    ...preview,
    'P: pause / resume',
    'R: restart',
    '',
    stopped ? `${yellow}GAME OVER${reset}` : paused ? `${yellow}PAUSED${reset}` : '',
    stopped ? 'R: play again' : paused ? 'P: resume' : '',
  ];
  const rows = Array.from({ length: 20 }, (_, row) => {
    const cells = Array.from({ length: 10 }, (_, column) => {
      const occupied = piece?.cells.some(([x, y]) =>
        piece.x + x === column && piece.y + y === row);
      const type = occupied ? piece.type : board[row]?.[column];
      return type
        ? `${TETROMINOES[type].color}██${reset}`
        : `${dim}··${reset}`;
    }).join('');
    return `${cyan}║${reset}${cells}${cyan}║${reset}` +
      (sidebar[row] ? `  ${sidebar[row]}` : '');
  });

  return [
    `${cyan}     T E T R I S${reset}`,
    `${cyan}╔${'═'.repeat(20)}╗${reset}`,
    ...rows,
    `${cyan}╚${'═'.repeat(20)}╝${reset}`,
  ].join('\n');
}
