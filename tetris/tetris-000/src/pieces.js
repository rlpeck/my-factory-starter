import { BOARD_WIDTH } from './display.js';

// Cell offsets for each tetromino in its initial orientation.
export const TETROMINOES = {
  I: [[0, 0], [1, 0], [2, 0], [3, 0]],
  O: [[0, 0], [1, 0], [0, 1], [1, 1]],
  T: [[1, 0], [0, 1], [1, 1], [2, 1]],
  S: [[1, 0], [2, 0], [0, 1], [1, 1]],
  Z: [[0, 0], [1, 0], [1, 1], [2, 1]],
  J: [[0, 0], [0, 1], [1, 1], [2, 1]],
  L: [[2, 0], [0, 1], [1, 1], [2, 1]],
};

export function createPiece(random = Math.random) {
  const types = Object.keys(TETROMINOES);
  const type = types[Math.floor(random() * types.length)];
  const cells = TETROMINOES[type].map(([x, y]) => [x, y]);
  const width = Math.max(...cells.map(([x]) => x)) + 1;
  return { type, cells, x: Math.floor((BOARD_WIDTH - width) / 2), y: 0 };
}
