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

// Rotate within a fixed box so four turns restore the original position.
// Try nearby horizontal positions when a wall or settled block blocks the turn.
export function rotatePiece(piece, board = []) {
  if (piece.type === 'O') return true;
  const size = piece.type === 'I' ? 4 : 3;
  const cells = piece.cells.map(([x, y]) => [size - 1 - y, x]);
  const offsets = piece.type === 'I' ? [0, -1, 1, -2, 2, -3, 3] : [0, -1, 1, -2, 2];
  for (const dx of offsets) {
    const candidate = { ...piece, cells, x: piece.x + dx };
    if (!canPlace(candidate, board)) continue;
    piece.cells = cells;
    piece.x = candidate.x;
    return true;
  }
  return false;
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
