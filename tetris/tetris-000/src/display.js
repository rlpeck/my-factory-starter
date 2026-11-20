import { getLevel } from './progression.js';

export const BOARD_WIDTH = 10;
export const BOARD_HEIGHT = 20;

export function renderDisplay({ score = 0, lines = 0, activePiece = null, board = [] } = {}) {
  const border = `+${'-'.repeat(BOARD_WIDTH * 2)}+`;
  const activeCells = new Set(activePiece?.cells.map(([x, y]) =>
    `${x + activePiece.x},${y + activePiece.y}`));
  const boardRows = Array.from({ length: BOARD_HEIGHT }, (_, y) =>
    '|' + Array.from({ length: BOARD_WIDTH }, (_, x) =>
      activeCells.has(`${x},${y}`) || board[y]?.[x] ? '[]' : '  ').join('') + '|');
  return [
    `TETRIS | Score: ${score} | Level: ${getLevel({ lines })}`,
    border,
    ...boardRows,
    border,
    'Move: Left/Right | Rotate: Up | Down: Soft | Space: Hard | Quit: Q / Ctrl+C',
  ].join('\n');
}
