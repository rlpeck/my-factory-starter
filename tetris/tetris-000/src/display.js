import { TETROMINOES } from './pieces.js';

const cyan = '\x1b[96m';
const yellow = '\x1b[93m';
const dim = '\x1b[2m';
const reset = '\x1b[0m';

export function renderBoard(piece = null, board = [], { score = 0, lines = 0 } = {}) {
  const sidebar = [
    `${yellow}Score: ${score}${reset}`,
    `Lines: ${lines}`,
    '',
    'Controls',
    '← / →: move',
    '↓: soft drop',
    '↑: rotate',
    'Q / Esc: quit',
    'Ctrl+C: quit',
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
