'use strict';

const WIDTH = 10;
const HEIGHT = 20;
const GRAVITY_MS = 750;
const LINE_POINTS = [0, 100, 300, 500, 800];

// Coordinates relative to a square rotation box, with integer cell positions.
const SHAPES = {
  I: { size: 4, cells: [[0, 1], [1, 1], [2, 1], [3, 1]] },
  O: { size: 2, cells: [[0, 0], [1, 0], [0, 1], [1, 1]] },
  T: { size: 3, cells: [[1, 0], [0, 1], [1, 1], [2, 1]] },
  S: { size: 3, cells: [[1, 0], [2, 0], [0, 1], [1, 1]] },
  Z: { size: 3, cells: [[0, 0], [1, 0], [1, 1], [2, 1]] },
  J: { size: 3, cells: [[0, 0], [0, 1], [1, 1], [2, 1]] },
  L: { size: 3, cells: [[2, 0], [0, 1], [1, 1], [2, 1]] },
};

const emptyRow = () => Array(WIDTH).fill(null);

class Game {
  constructor({ random = Math.random } = {}) {
    this.board = Array.from({ length: HEIGHT }, emptyRow);
    this.score = 0;
    this.gameOver = false;
    this.active = null;
    this._elapsed = 0;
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
    const { size, cells } = SHAPES[type];
    const piece = { type, x: Math.floor((WIDTH - size) / 2), y: 0, cells: cells.map(cell => [...cell]) };
    this.active = this._fits(piece) ? piece : null;
    this.gameOver = this.active === null;
  }

  _fits({ x, y, cells }) {
    return cells.every(([dx, dy]) => {
      const col = x + dx;
      const row = y + dy;
      return col >= 0 && col < WIDTH && row >= 0 && row < HEIGHT && this.board[row][col] === null;
    });
  }

  _move(dx, dy) {
    if (!this.active) return false;
    const piece = { ...this.active, x: this.active.x + dx, y: this.active.y + dy };
    if (!this._fits(piece)) return false;
    this.active = piece;
    return true;
  }

  moveLeft() { return this._move(-1, 0); }
  moveRight() { return this._move(1, 0); }

  rotate() {
    if (!this.active || this.active.type === 'O') return false;
    const { size } = SHAPES[this.active.type];
    const cells = this.active.cells.map(([x, y]) => [size - 1 - y, x]);
    // Try the current position first, then small horizontal wall kicks.
    for (const dx of [0, -1, 1, -2, 2]) {
      const piece = { ...this.active, x: this.active.x + dx, cells };
      if (this._fits(piece)) {
        this.active = piece;
        return true;
      }
    }
    return false;
  }

  _lock() {
    const { x, y, cells, type } = this.active;
    for (const [dx, dy] of cells) this.board[y + dy][x + dx] = type;
    const remaining = this.board.filter(row => row.some(cell => cell === null));
    const cleared = HEIGHT - remaining.length;
    this.board = [...Array.from({ length: cleared }, emptyRow), ...remaining];
    this.score += LINE_POINTS[cleared];
    this._elapsed = 0;
    this._spawn();
  }

  softDrop() {
    if (!this.active) return false;
    if (!this._move(0, 1)) {
      this._lock();
      return false;
    }
    this.score++;
    return true;
  }

  hardDrop() {
    if (!this.active) return 0;
    let distance = 0;
    while (this._move(0, 1)) distance++;
    this.score += distance * 2;
    this._lock();
    return distance;
  }

  // The caller supplies elapsed time; a new piece gets a full gravity interval.
  advance(elapsedMs) {
    if (!this.active || !Number.isFinite(elapsedMs) || elapsedMs <= 0) return;
    this._elapsed += elapsedMs;
    while (this._elapsed >= GRAVITY_MS) {
      this._elapsed -= GRAVITY_MS;
      if (!this._move(0, 1)) {
        this._lock();
        break;
      }
    }
  }
}

module.exports = { Game, WIDTH, HEIGHT, GRAVITY_MS };
