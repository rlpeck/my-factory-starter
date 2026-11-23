import { canPlace, movePiece, rotatePiece, spawnPiece } from './pieces.js';

export function createGame(random = Math.random) {
  return {
    board: Array.from({ length: 20 }, () => Array(10).fill(null)),
    activePiece: spawnPiece(random),
    nextPiece: spawnPiece(random),
    stopped: false,
    paused: false,
    score: 0,
    lines: 0,
    random,
  };
}

export function togglePause(game) {
  if (game.stopped) return false;
  game.paused = !game.paused;
  return true;
}

export function restart(game) {
  Object.assign(game, createGame(game.random));
}

export function move(game, dx) {
  return !game.paused && !game.stopped && movePiece(game.activePiece, dx, game.board);
}

export function rotate(game) {
  return !game.paused && !game.stopped && rotatePiece(game.activePiece, game.board);
}

export function fallDelay(game) {
  return Math.max(100, 700 - Math.floor(game.lines / 10) * 60);
}

export function hardDrop(game) {
  if (game.paused || game.stopped) return false;
  while (movePiece(game.activePiece, 0, game.board, 1)) {}
  return step(game);
}

// Both gravity and soft drop advance one row, locking on contact.
export function step(game) {
  if (game.paused || game.stopped) return false;
  if (movePiece(game.activePiece, 0, game.board, 1)) return true;
  const piece = game.activePiece;
  for (const [x, y] of piece.cells) {
    game.board[piece.y + y][piece.x + x] = piece.type;
  }
  const remaining = game.board.filter(row => !row.every(Boolean));
  const cleared = game.board.length - remaining.length;
  if (cleared) {
    game.board = [
      ...Array.from({ length: cleared }, () => Array(10).fill(null)),
      ...remaining,
    ];
    game.lines += cleared;
    // Standard single/double/triple/Tetris awards, without a level multiplier.
    game.score += [0, 100, 300, 500, 800][cleared];
  }
  game.activePiece = game.nextPiece;
  game.nextPiece = spawnPiece(game.random);
  if (!canPlace(game.activePiece, game.board)) {
    game.activePiece = null;
    game.stopped = true;
  }
  return true;
}
