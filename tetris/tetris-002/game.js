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
const emptyRow = () => Array(WIDTH).fill('.');

// Fixtures describe settled blocks only, with one string per row, top to bottom.
function initialBoard(rows) {
  if (rows === undefined) return Array.from({length: HEIGHT}, emptyRow);
  if (!Array.isArray(rows) || rows.length !== HEIGHT) {
    throw new TypeError(`Board fixture must contain ${HEIGHT} rows`);
  }
  return Array.from(rows, row => {
    if (typeof row !== 'string' || row.length !== WIDTH || !/^[.IJLOSTZ]+$/.test(row) || !row.includes('.')) {
      throw new TypeError(`Board rows must contain ${WIDTH} valid cells and at least one empty cell`);
    }
    return [...row];
  });
}

function shuffledPieces(random) {
  const kinds = Object.keys(SHAPES);
  let bag = [];
  return () => {
    if (!bag.length) {
      bag = [...kinds];
      for (let i = bag.length - 1; i > 0; i--) {
        const j = Math.floor(random() * (i + 1));
        [bag[i], bag[j]] = [bag[j], bag[i]];
      }
    }
    return bag.pop();
  };
}

function cells(piece) {
  return piece.shape.flatMap((row, y) => [...row].flatMap((block, x) =>
    block === '.' ? [] : [[piece.x + x, piece.y + y]]));
}

class Game {
  #nextPiece;
  #board;
  #score = 0;
  #over = false;
  #active = null;

  constructor({random = Math.random, nextPiece = shuffledPieces(random), board} = {}) {
    this.#nextPiece = nextPiece;
    this.#board = initialBoard(board);
    this.#spawn();
  }

  get score() { return this.#score; }
  get over() { return this.#over; }
  get active() {
    return this.#active && {...this.#active, shape: [...this.#active.shape]};
  }

  #spawn() {
    const kind = this.#nextPiece();
    if (typeof kind !== 'string' || !Object.hasOwn(SHAPES, kind)) {
      throw new TypeError('Piece source must return a tetromino kind');
    }
    const shape = SHAPES[kind];
    this.#active = {kind, shape, x: Math.floor((WIDTH - shape.length) / 2), y: 0};
    if (!this.#fits(this.#active)) {
      this.#active = null;
      this.#over = true;
    }
  }

  #fits(piece) {
    return cells(piece).every(([x, y]) =>
      x >= 0 && x < WIDTH && y >= 0 && y < HEIGHT && this.#board[y][x] === '.');
  }

  move(dx, dy) {
    if (this.#over || !((dy === 0 && (dx === -1 || dx === 1)) || (dx === 0 && dy === 1))) {
      return false;
    }
    const piece = {...this.#active, x: this.#active.x + dx, y: this.#active.y + dy};
    if (!this.#fits(piece)) return false;
    this.#active = piece;
    return true;
  }

  rotate() {
    if (this.#over) return;
    const {shape, x, y} = this.#active;
    const rotated = shape.map((row, i) => shape.map((_, j) => shape[shape.length - 1 - j][i]).join(''));
    // Try nearby positions when the wall, floor, or stack blocks rotation.
    for (const [dx, dy] of [[0, 0], [-1, 0], [1, 0], [-2, 0], [2, 0], [0, -1], [0, -2]]) {
      // A two-cell kick must not skip a blocked one-cell translation.
      if ((Math.abs(dx) === 2 || Math.abs(dy) === 2) &&
          !this.#fits({...this.#active, x: x + dx / 2, y: y + dy / 2})) continue;
      const piece = {...this.#active, shape: rotated, x: x + dx, y: y + dy};
      if (this.#fits(piece)) {
        this.#active = piece;
        return;
      }
    }
  }

  step(softDrop = false) {
    if (this.#over) return;
    if (!this.move(0, 1)) this.#lock();
    else if (softDrop) this.#score++;
  }

  hardDrop() {
    if (this.#over) return;
    while (this.move(0, 1)) this.#score += 2;
    this.#lock();
  }

  #lock() {
    for (const [x, y] of cells(this.#active)) this.#board[y][x] = this.#active.kind;
    this.#board = this.#board.filter(row => row.includes('.'));
    const cleared = HEIGHT - this.#board.length;
    this.#score += LINE_POINTS[cleared];
    this.#board.unshift(...Array.from({length: cleared}, emptyRow));
    this.#spawn();
  }

  visibleBoard() {
    const board = this.#board.map(row => [...row]);
    if (this.#active) {
      for (const [x, y] of cells(this.#active)) board[y][x] = this.#active.kind;
    }
    return board;
  }
}

module.exports = {Game, WIDTH, HEIGHT};
