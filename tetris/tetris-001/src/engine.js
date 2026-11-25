export const WIDTH = 10;
export const HEIGHT = 20;

const shapes = {
  I: ['....', 'IIII', '....', '....'],
  J: ['J..', 'JJJ', '...'],
  L: ['..L', 'LLL', '...'],
  O: ['OO', 'OO'],
  S: ['.SS', 'SS.', '...'],
  T: ['.T.', 'TTT', '...'],
  Z: ['ZZ.', '.ZZ', '...'],
};

const linePoints = [0, 100, 300, 500, 800];
const emptyRow = () => Array(WIDTH).fill(null);

export function pieceCells({ type, x, y, rotation }) {
  const shape = shapes[type];
  const cells = [];
  for (let row = 0; row < shape.length; row++) {
    for (let col = 0; col < shape.length; col++) {
      if (shape[row][col] === '.') continue;
      let dx = col;
      let dy = row;
      for (let turn = 0; turn < rotation; turn++) {
        [dx, dy] = [shape.length - 1 - dy, dx];
      }
      cells.push({ x: x + dx, y: y + dy });
    }
  }
  return cells;
}

export class Game {
  #random;
  #bag = [];

  constructor(random = Math.random) {
    this.#random = random;
    this.board = Array.from({ length: HEIGHT }, emptyRow);
    this.score = 0;
    this.lines = 0;
    this.gameOver = false;
    this.#spawn();
  }

  #spawn() {
    if (this.#bag.length === 0) {
      this.#bag = Object.keys(shapes);
      for (let i = this.#bag.length - 1; i > 0; i--) {
        const j = Math.floor(this.#random() * (i + 1));
        [this.#bag[i], this.#bag[j]] = [this.#bag[j], this.#bag[i]];
      }
    }
    const type = this.#bag.pop();
    const piece = { type, x: Math.floor((WIDTH - shapes[type].length) / 2), y: 0, rotation: 0 };
    this.gameOver = this.#blocked(piece);
    this.active = this.gameOver ? null : piece;
  }

  #blocked(piece) {
    return pieceCells(piece).some(({ x, y }) =>
      x < 0 || x >= WIDTH || y < 0 || y >= HEIGHT || this.board[y][x] !== null);
  }

  #tryMove(piece) {
    if (this.#blocked(piece)) return false;
    this.active = piece;
    return true;
  }

  move(direction) {
    if (this.gameOver || (direction !== -1 && direction !== 1)) return false;
    return this.#tryMove({ ...this.active, x: this.active.x + direction });
  }

  rotate(direction = 1) {
    if (this.gameOver || (direction !== -1 && direction !== 1)) return false;
    if (this.active.type === 'O') return true;
    const rotation = (this.active.rotation + direction + 4) % 4;
    // Try the original column before nudging the piece away from an obstruction.
    return [0, -1, 1, -2, 2].some(dx =>
      this.#tryMove({ ...this.active, rotation, x: this.active.x + dx }));
  }

  #down() {
    return this.#tryMove({ ...this.active, y: this.active.y + 1 });
  }

  #lock() {
    for (const { x, y } of pieceCells(this.active)) {
      this.board[y][x] = this.active.type;
    }
    const remaining = this.board.filter(row => row.includes(null));
    const cleared = HEIGHT - remaining.length;
    this.board = [...Array.from({ length: cleared }, emptyRow), ...remaining];
    this.lines += cleared;
    this.score += linePoints[cleared];
    this.#spawn();
  }

  tick() {
    if (!this.gameOver && !this.#down()) this.#lock();
  }

  softDrop() {
    if (this.gameOver) return;
    if (this.#down()) this.score++;
    else this.#lock();
  }

  hardDrop() {
    if (this.gameOver) return;
    while (this.#down()) this.score += 2;
    this.#lock();
  }
}
