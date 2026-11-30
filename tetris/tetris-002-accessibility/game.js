export const WIDTH = 10;
export const HEIGHT = 20;

const SHAPES = {
  I: ['....', '####', '....', '....'],
  O: ['##', '##'],
  T: ['.#.', '###', '...'],
  J: ['#..', '###', '...'],
  L: ['..#', '###', '...'],
  S: ['.##', '##.', '...'],
  Z: ['##.', '.##', '...'],
};

const emptyRow = () => Array(WIDTH).fill(null);

export function* sevenBag(random = Math.random) {
  while (true) {
    const bag = Object.keys(SHAPES);
    for (let i = bag.length - 1; i > 0; i--) {
      const j = Math.floor(random() * (i + 1));
      [bag[i], bag[j]] = [bag[j], bag[i]];
    }
    yield* bag;
  }
}

export function cells({ shape, x, y }) {
  return shape.flatMap((row, dy) => [...row].flatMap((cell, dx) =>
    cell === '#' ? [[x + dx, y + dy]] : []));
}

export class Game {
  board = Array.from({ length: HEIGHT }, emptyRow);
  active = null;
  score = 0;
  gameOver = false;
  nextId = 1;

  constructor(pieces = sevenBag()) {
    this.pieces = pieces;
    this.spawn();
  }

  spawn() {
    const type = this.pieces.next().value;
    const shape = SHAPES[type];
    const piece = { type, shape, x: Math.floor((WIDTH - shape.length) / 2), y: 0, id: this.nextId++ };
    if (this.fits(piece)) this.active = piece;
    else {
      this.active = null;
      this.gameOver = true;
    }
  }

  fits(piece) {
    return cells(piece).every(([x, y]) => x >= 0 && x < WIDTH && y >= 0 && y < HEIGHT && !this.board[y][x]);
  }

  move(dx, dy = 0) {
    if (!this.active) return false;
    const piece = { ...this.active, x: this.active.x + dx, y: this.active.y + dy };
    if (!this.fits(piece)) return false;
    this.active = piece;
    return true;
  }

  rotate() {
    if (!this.active || this.active.type === 'O') return false;
    const { shape, x, y } = this.active;
    const rotated = shape.map((row, i) => [...row].map((_, j) => shape[shape.length - 1 - j][i]).join(''));
    for (const [dx, dy] of [[0, 0], [-1, 0], [1, 0], [-2, 0], [2, 0], [0, -1], [0, -2]]) {
      const piece = { ...this.active, shape: rotated, x: x + dx, y: y + dy };
      if (this.fits(piece)) {
        this.active = piece;
        return true;
      }
    }
    return false;
  }

  tick() {
    if (this.active && !this.move(0, 1)) this.lock();
  }

  softDrop() {
    if (!this.active) return;
    if (this.move(0, 1)) this.score++;
    else this.lock();
  }

  hardDrop() {
    if (!this.active) return;
    while (this.move(0, 1)) this.score += 2;
    this.lock();
  }

  lock() {
    const { id, type } = this.active;
    for (const [x, y] of cells(this.active)) this.board[y][x] = { id, type };
    const remaining = this.board.filter(row => !row.every(Boolean));
    const cleared = HEIGHT - remaining.length;
    this.board = [...Array.from({ length: cleared }, emptyRow), ...remaining];
    this.score += [0, 100, 300, 500, 800][cleared];
    this.spawn();
  }
}
