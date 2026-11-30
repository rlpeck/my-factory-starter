'use strict';

const WIDTH = 10;
const HEIGHT = 20;
// Padded squares keep the rotation pivot stable. O does not rotate.
const SHAPES = {
  I: ['....', 'IIII', '....', '....'],
  J: ['J..', 'JJJ', '...'],
  L: ['..L', 'LLL', '...'],
  O: ['OO', 'OO'],
  S: ['.SS', 'SS.', '...'],
  T: ['.T.', 'TTT', '...'],
  Z: ['ZZ.', '.ZZ', '...'],
};
const LINE_POINTS = [0, 100, 300, 500, 800];
const KICKS = [[0, 0], [-1, 0], [1, 0], [-2, 0], [2, 0], [0, -1], [0, -2]];

function emptyRow() {
  return Array(WIDTH).fill(null);
}

function cells(piece) {
  const result = [];
  piece.shape.forEach((row, y) => {
    row.forEach((type, x) => {
      if (type !== '.') result.push({ x: x + piece.x, y: y + piece.y, type });
    });
  });
  return result;
}

class Tetris {
  constructor({ random = Math.random } = {}) {
    this.board = Array.from({ length: HEIGHT }, emptyRow);
    this.score = 0;
    this.lines = 0;
    this.gameOver = false;
    this.active = null;
    this._random = random;
    this._bag = [];
    this._spawn();
  }

  _spawn() {
    if (!this._bag.length) {
      this._bag = Object.keys(SHAPES);
      for (let i = this._bag.length - 1; i > 0; i--) {
        const j = Math.floor(this._random() * (i + 1));
        [this._bag[i], this._bag[j]] = [this._bag[j], this._bag[i]];
      }
    }
    const type = this._bag.pop();
    const shape = SHAPES[type].map(row => [...row]);
    const piece = { type, shape, x: Math.floor((WIDTH - shape.length) / 2), y: 0 };
    if (this._fits(piece)) this.active = piece;
    else {
      this.active = null;
      this.gameOver = true;
    }
  }

  _fits(piece) {
    return cells(piece).every(({ x, y }) =>
      x >= 0 && x < WIDTH && y >= 0 && y < HEIGHT && this.board[y][x] === null);
  }

  _translate(dx, dy) {
    if (!this.active) return false;
    const next = { ...this.active, x: this.active.x + dx, y: this.active.y + dy };
    if (!this._fits(next)) return false;
    this.active = next;
    return true;
  }

  move(direction) {
    if (direction !== -1 && direction !== 1) return false;
    return this._translate(direction, 0);
  }

  rotate() {
    if (!this.active || this.active.type === 'O') return false;
    const { shape } = this.active;
    const rotated = shape.map((row, y) => row.map((_, x) => shape[shape.length - 1 - x][y]));
    for (const [dx, dy] of KICKS) {
      const next = { ...this.active, shape: rotated, x: this.active.x + dx, y: this.active.y + dy };
      if (this._fits(next)) {
        this.active = next;
        return true;
      }
    }
    return false;
  }

  tick() {
    if (!this.active) return false;
    if (this._translate(0, 1)) return true;
    this._lock();
    return false;
  }

  softDrop() {
    if (!this.tick()) return false;
    this.score++;
    return true;
  }

  hardDrop() {
    if (!this.active) return 0;
    let distance = 0;
    while (this._translate(0, 1)) distance++;
    this.score += 2 * distance;
    this._lock();
    return distance;
  }

  _lock() {
    for (const { x, y, type } of cells(this.active)) this.board[y][x] = type;
    const remaining = this.board.filter(row => row.includes(null));
    const cleared = HEIGHT - remaining.length;
    this.board = [...Array.from({ length: cleared }, emptyRow), ...remaining];
    this.lines += cleared;
    this.score += LINE_POINTS[cleared];
    this._spawn();
  }

  activeCells() {
    return this.active ? cells(this.active) : [];
  }
}

module.exports = { Tetris, WIDTH, HEIGHT };
