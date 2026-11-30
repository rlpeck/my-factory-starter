export const WIDTH = 10;
export const HEIGHT = 20;

const SHAPES = {
  I: [[0, 0, 0, 0], [1, 1, 1, 1], [0, 0, 0, 0], [0, 0, 0, 0]],
  J: [[1, 0, 0], [1, 1, 1], [0, 0, 0]],
  L: [[0, 0, 1], [1, 1, 1], [0, 0, 0]],
  O: [[1, 1], [1, 1]],
  S: [[0, 1, 1], [1, 1, 0], [0, 0, 0]],
  T: [[0, 1, 0], [1, 1, 1], [0, 0, 0]],
  Z: [[1, 1, 0], [0, 1, 1], [0, 0, 0]],
};

const emptyRow = () => Array(WIDTH).fill(null);

export function* cells({ x, y, shape }) {
  for (const [row, values] of shape.entries()) {
    for (const [column, filled] of values.entries()) {
      if (filled) yield [x + column, y + row];
    }
  }
}

export class Game {
  constructor(random = Math.random) {
    this.board = Array.from({ length: HEIGHT }, emptyRow);
    this.score = 0;
    this.over = false;
    this.random = random;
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
    const kind = this.bag.pop();
    const shape = SHAPES[kind];
    this.active = { kind, shape, x: Math.floor((WIDTH - shape.length) / 2), y: 0 };
    if (!this.fits(this.active)) this.over = true;
  }

  fits(piece) {
    for (const [x, y] of cells(piece)) {
      if (x < 0 || x >= WIDTH || y < 0 || y >= HEIGHT || this.board[y][x]) return false;
    }
    return true;
  }

  move(dx, dy) {
    if (this.over) return false;
    const next = { ...this.active, x: this.active.x + dx, y: this.active.y + dy };
    if (!this.fits(next)) return false;
    this.active = next;
    return true;
  }

  rotate() {
    if (this.over) return false;
    const { shape } = this.active;
    const rotated = shape.map((row, y) => row.map((_, x) => shape[shape.length - 1 - x][y]));
    for (const [dx, dy] of [[0, 0], [-1, 0], [1, 0], [-2, 0], [2, 0], [0, -1], [0, -2]]) {
      const next = { ...this.active, shape: rotated, x: this.active.x + dx, y: this.active.y + dy };
      if (this.fits(next)) {
        this.active = next;
        return true;
      }
    }
    return false;
  }

  tick(softDrop = false) {
    if (this.over) return;
    if (this.move(0, 1)) {
      if (softDrop) this.score++;
    } else {
      this.lock();
    }
  }

  hardDrop() {
    if (this.over) return;
    while (this.move(0, 1)) this.score += 2;
    this.lock();
  }

  lock() {
    for (const [x, y] of cells(this.active)) this.board[y][x] = this.active.kind;
    const remaining = this.board.filter((row) => !row.every(Boolean));
    const cleared = HEIGHT - remaining.length;
    this.board = [...Array.from({ length: cleared }, emptyRow), ...remaining];
    this.score += [0, 100, 300, 500, 800][cleared];
    this.spawn();
  }
}
