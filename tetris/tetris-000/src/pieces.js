export const TETROMINOES = {
  I: { color: '\x1b[96m', cells: [[0, 0], [1, 0], [2, 0], [3, 0]] },
  O: { color: '\x1b[93m', cells: [[0, 0], [1, 0], [0, 1], [1, 1]] },
  T: { color: '\x1b[95m', cells: [[1, 0], [0, 1], [1, 1], [2, 1]] },
  S: { color: '\x1b[92m', cells: [[1, 0], [2, 0], [0, 1], [1, 1]] },
  Z: { color: '\x1b[91m', cells: [[0, 0], [1, 0], [1, 1], [2, 1]] },
  J: { color: '\x1b[94m', cells: [[0, 0], [0, 1], [1, 1], [2, 1]] },
  L: { color: '\x1b[38;5;208m', cells: [[2, 0], [0, 1], [1, 1], [2, 1]] },
};

export function canPlace(piece, board = []) {
  return piece.cells.every(([cellX, cellY]) => {
    const x = piece.x + cellX;
    const y = piece.y + cellY;
    return x >= 0 && x < 10 && y >= 0 && y < 20 && !board[y]?.[x];
  });
}

export function movePiece(piece, dx, board = [], dy = 0) {
  const candidate = { ...piece, x: piece.x + dx, y: piece.y + dy };
  if (!canPlace(candidate, board)) return false;
  piece.x = candidate.x;
  piece.y = candidate.y;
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
