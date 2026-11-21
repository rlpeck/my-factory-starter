import { BOARD_WIDTH, BOARD_HEIGHT } from './display.js';
import { createPiece } from './pieces.js';

export { FALL_INTERVAL_MS } from './progression.js';

export function createBoard() {
  return Array.from({ length: BOARD_HEIGHT }, () => Array(BOARD_WIDTH).fill(null));
}

export function restartGame(state, random = Math.random) {
  Object.assign(state, {
    board: createBoard(), activePiece: createPiece(random),
    score: 0, lines: 0, gameOver: false, paused: false,
  });
}

export function togglePause(state) {
  if (state.gameOver) return false;
  state.paused = !state.paused;
  return true;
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
  if (state.gameOver || state.paused || !piece) return false;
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

// Remove full rows together so adjacent clears cannot be skipped.
// Award 100/300/500/800 points for one/two/three/four lines.
export function clearLines(state) {
  const remaining = state.board.filter(row => !row.every(Boolean));
  const cleared = BOARD_HEIGHT - remaining.length;
  if (!cleared) return 0;
  state.board = [
    ...Array.from({ length: cleared }, () => Array(BOARD_WIDTH).fill(null)),
    ...remaining,
  ];
  state.lines = (state.lines ?? 0) + cleared;
  state.score = (state.score ?? 0) + [0, 100, 300, 500, 800][cleared];
  return cleared;
}

// Gravity and soft drop share the same step: descend, or lock and spawn.
export function dropPiece(state, random = Math.random) {
  const piece = state.activePiece;
  if (state.gameOver || state.paused || !piece) return false;
  const candidate = { ...piece, y: piece.y + 1 };
  if (canPlace(state.board, candidate)) {
    state.activePiece = candidate;
  } else {
    for (const [dx, dy] of piece.cells) {
      state.board[piece.y + dy][piece.x + dx] = piece.type;
    }
    clearLines(state);
    const next = createPiece(random);
    // Leave no active piece if the stack blocks spawning; never overwrite it.
    state.gameOver = !canPlace(state.board, next);
    state.activePiece = state.gameOver ? null : next;
  }
  return true;
}

// Descend to the last valid row, then lock exactly once (including at the floor).
export function hardDrop(state, random = Math.random) {
  if (state.gameOver || state.paused || !state.activePiece) return false;
  while (canPlace(state.board, { ...state.activePiece, y: state.activePiece.y + 1 })) {
    state.activePiece.y++;
  }
  return dropPiece(state, random);
}

export function moveHorizontal(state, direction) {
  if (state.gameOver || state.paused || !state.activePiece || (direction !== -1 && direction !== 1)) return false;
  const candidate = { ...state.activePiece, x: state.activePiece.x + direction };
  if (!canPlace(state.board, candidate)) return false;
  state.activePiece = candidate;
  return true;
}
