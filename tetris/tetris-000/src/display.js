export const BOARD_WIDTH = 10;
export const BOARD_HEIGHT = 20;

export function renderDisplay({ score = 0 } = {}) {
  const border = `+${'-'.repeat(BOARD_WIDTH * 2)}+`;
  const emptyRow = `|${' '.repeat(BOARD_WIDTH * 2)}|`;
  return [
    `TETRIS | Score: ${score}`,
    border,
    ...Array(BOARD_HEIGHT).fill(emptyRow),
    border,
    'Quit: Q / Ctrl+C',
  ].join('\n');
}
