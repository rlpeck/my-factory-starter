export const BOARD_WIDTH = 10;
export const BOARD_HEIGHT = 20;
export function renderDisplay() {
  const border = `+${'-'.repeat(BOARD_WIDTH * 2)}+`;
  return ['Tetris | Score: 0', border,
    ...Array.from({ length: BOARD_HEIGHT }, () => `|${'  '.repeat(BOARD_WIDTH)}|`),
    border, 'Quit: Q / Ctrl+C'].join('\n');
}
