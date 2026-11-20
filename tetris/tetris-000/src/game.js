import { BOARD_WIDTH, BOARD_HEIGHT } from './display.js';

export function createBoard() {
  return Array.from({ length: BOARD_HEIGHT }, () => Array(BOARD_WIDTH).fill(null));
}

export function canPlace(board, piece) {
  return piece.cells.every(([dx, dy]) => {
    const x = piece.x + dx;
    const y = piece.y + dy;
    return x >= 0 && x < BOARD_WIDTH && y >= 0 && y < BOARD_HEIGHT && !board[y][x];
  });
}

// Rotate clockwise within the piece's bounding box, keeping its origin fixed.
// No wall kicks: a blocked rotation leaves the active piece unchanged.
export function rotatePiece(state) {
  const piece = state.activePiece;
  if (!piece) return false;
  if (piece.type === 'O') return true;
  const height = Math.max(...piece.cells.map(([, y]) => y)) + 1;
  const candidate = {
    ...piece,
    cells: piece.cells.map(([x, y]) => [height - 1 - y, x]),
  };
  if (!canPlace(state.board, candidate)) return false;
  state.activePiece = candidate;
  return true;
}

export function moveHorizontal(state, direction) {
  if (!state.activePiece || (direction !== -1 && direction !== 1)) return false;
  const candidate = { ...state.activePiece, x: state.activePiece.x + direction };
  if (!canPlace(state.board, candidate)) return false;
  state.activePiece = candidate;
  return true;
}
