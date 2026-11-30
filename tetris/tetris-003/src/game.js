const WIDTH = 10;
const HEIGHT = 20;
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

function* cells({ shape, x, y }) {
  for (let row = 0; row < shape.length; row++) {
    for (let col = 0; col < shape[row].length; col++) {
      const type = shape[row][col];
      if (type !== '.') yield { x: x + col, y: y + row, type };
    }
  }
}

class Game {
  constructor(random = Math.random) {
    this.random = random;
    this.board = Array.from({ length: HEIGHT }, emptyRow);
    this.score = 0;
    this.gameOver = false;
    this.bag = [];
    this.spawn();
  }

  spawn() {
    if (!this.bag.length) {
      this.bag = Object.keys(SHAPES);
      for (let i = this.bag.length - 1; i > 0; i--) {
        const j = Math.floor(this.random() * (i + 1));
        [this.bag[i], this.bag[j]] = [this.bag[j], this.bag[i]];
      }
    }
    const type = this.bag.pop();
    const shape = SHAPES[type];
    const piece = { type, shape, x: Math.floor((WIDTH - shape.length) / 2), y: 0 };
    this.gameOver = !this.fits(piece);
    this.active = this.gameOver ? null : piece;
  }

  fits(piece) {
    for (const { x, y } of cells(piece)) {
      if (x < 0 || x >= WIDTH || y < 0 || y >= HEIGHT || this.board[y][x]) return false;
    }
    return true;
  }

  move(dx, dy = 0) {
    if (this.gameOver) return false;
    const piece = { ...this.active, x: this.active.x + dx, y: this.active.y + dy };
    if (!this.fits(piece)) return false;
    this.active = piece;
    return true;
  }

  rotate() {
    if (this.gameOver || this.active.type === 'O') return false;
    const original = this.active.shape;
    const shape = original.map((_, row) => original.map(line => line[row]).reverse().join(''));
    for (const [dx, dy] of KICKS) {
      const piece = { ...this.active, shape, x: this.active.x + dx, y: this.active.y + dy };
      if (this.fits(piece)) {
        this.active = piece;
        return true;
      }
    }
    return false;
  }

  step() {
    if (!this.gameOver && !this.move(0, 1)) this.lock();
  }

  hardDrop() {
    if (this.gameOver) return;
    while (this.move(0, 1)) {}
    this.lock();
  }

  lock() {
    for (const { x, y, type } of cells(this.active)) this.board[y][x] = type;
    const remaining = this.board.filter(row => !row.every(Boolean));
    const cleared = HEIGHT - remaining.length;
    this.board = [...Array.from({ length: cleared }, emptyRow), ...remaining];
    this.score += LINE_POINTS[cleared];
    this.spawn();
  }

  displayBoard() {
    const board = this.board.map(row => row.slice());
    if (this.active) {
      for (const { x, y, type } of cells(this.active)) board[y][x] = type;
    }
    return board;
  }
}

module.exports = { Game, HEIGHT, WIDTH };
