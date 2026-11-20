export const BOARD_WIDTH = 10;
export const BOARD_HEIGHT = 20;

export function renderDisplay({ score = 0, activePiece = null, board = [] } = {}) {
  const border = `+${'-'.repeat(BOARD_WIDTH * 2)}+`;
  const activeCells = new Set(activePiece?.cells.map(([x, y]) =>
    `${x + activePiece.x},${y + activePiece.y}`));
  const boardRows = Array.from({ length: BOARD_HEIGHT }, (_, y) =>
    '|' + Array.from({ length: BOARD_WIDTH }, (_, x) =>
      activeCells.has(`${x},${y}`) || board[y]?.[x] ? '[]' : '  ').join('') + '|');
  return [
    `TETRIS | Score: ${score}`,
    border,
    ...boardRows,
    border,
    'Move: Left/Right | Rotate: Up | Drop: Down | Quit: Q / Ctrl+C',
  ].join('\n');
}
