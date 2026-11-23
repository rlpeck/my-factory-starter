export const TETROMINOES = {
  I: { color: '\x1b[96m', cells: [[0, 0], [1, 0], [2, 0], [3, 0]] },
  O: { color: '\x1b[93m', cells: [[0, 0], [1, 0], [0, 1], [1, 1]] },
  T: { color: '\x1b[95m', cells: [[1, 0], [0, 1], [1, 1], [2, 1]] },
  S: { color: '\x1b[92m', cells: [[1, 0], [2, 0], [0, 1], [1, 1]] },
  Z: { color: '\x1b[91m', cells: [[0, 0], [1, 0], [1, 1], [2, 1]] },
  J: { color: '\x1b[94m', cells: [[0, 0], [0, 1], [1, 1], [2, 1]] },
  L: { color: '\x1b[38;5;208m', cells: [[2, 0], [0, 1], [1, 1], [2, 1]] },
};

export function movePiece(piece, dx) {
  const x = piece.x + dx;
  if (!piece.cells.every(([cellX]) => x + cellX >= 0 && x + cellX < 10)) {
    return false;
  }
  piece.x = x;
  return true;
}

export function spawnPiece(random = Math.random) {
  const types = Object.keys(TETROMINOES);
  const type = types[Math.floor(random() * types.length)];
  const cells = TETROMINOES[type].cells;
  const width = Math.max(...cells.map(([x]) => x)) + 1;
  return {
    type,
    x: Math.floor((10 - width) / 2),
    y: 0,
    cells: cells.map(cell => [...cell]),
  };
}
