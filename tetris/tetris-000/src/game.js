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

export function moveHorizontal(state, direction) {
  if (!state.activePiece || (direction !== -1 && direction !== 1)) return false;
  const candidate = { ...state.activePiece, x: state.activePiece.x + direction };
  if (!canPlace(state.board, candidate)) return false;
  state.activePiece = candidate;
  return true;
}
