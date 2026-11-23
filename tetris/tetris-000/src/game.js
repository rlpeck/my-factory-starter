import { canPlace, movePiece, rotatePiece, spawnPiece } from './pieces.js';

export function createGame(random = Math.random) {
  return {
    board: Array.from({ length: 20 }, () => Array(10).fill(null)),
    activePiece: spawnPiece(random),
    stopped: false,
    random,
  };
}

export function move(game, dx) {
  return !game.stopped && movePiece(game.activePiece, dx, game.board);
}

export function rotate(game) {
  return !game.stopped && rotatePiece(game.activePiece, game.board);
}

// Both gravity and soft drop advance one row, locking on contact.
export function step(game) {
  if (game.stopped) return false;
  if (movePiece(game.activePiece, 0, game.board, 1)) return true;
  const piece = game.activePiece;
  for (const [x, y] of piece.cells) {
    game.board[piece.y + y][piece.x + x] = piece.type;
  }
  game.activePiece = spawnPiece(game.random);
  if (!canPlace(game.activePiece, game.board)) {
    game.activePiece = null;
    game.stopped = true;
  }
  return true;
}
