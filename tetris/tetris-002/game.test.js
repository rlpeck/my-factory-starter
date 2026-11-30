const assert = require('node:assert/strict');
const test = require('node:test');
const {Game, HEIGHT, WIDTH} = require('./game');

function fixture(overrides = {}) {
  return Array.from({length: HEIGHT}, (_, y) => overrides[y] ?? '.'.repeat(WIDTH));
}

function withPieces(first, board) {
  const pieces = [first, 'T'];
  return new Game({nextPiece: () => pieces.shift(), board});
}

test('board fixtures reject wrong dimensions, unknown cells and completed rows', () => {
  assert.throws(() => new Game({board: []}), /20 rows/);
  for (const row of ['.', 'X.........', 'JJJJJJJJJJ']) {
    assert.throws(() => new Game({board: fixture({0: row})}), /valid cells/);
  }
  assert.throws(() => new Game({nextPiece: () => 'unknown'}), /tetromino kind/);
});

test('game copies the initial board and returns independent visible snapshots', () => {
  const board = fixture({[HEIGHT - 1]: 'J.........'});
  const game = withPieces('T', board);
  board[HEIGHT - 1] = '.'.repeat(WIDTH);
  game.visibleBoard()[HEIGHT - 1][0] = '.';
  assert.equal(game.visibleBoard()[HEIGHT - 1][0], 'J');
});

test('score, game-over status, and active-piece snapshots cannot alter game state', () => {
  const game = withPieces('O');
  const original = game.active;
  const board = game.visibleBoard();
  assert.equal(Reflect.set(game, 'score', 99), false);
  assert.equal(Reflect.set(game, 'over', true), false);
  assert.equal(Reflect.set(game, 'active', null), false);

  const snapshot = game.active;
  snapshot.x = 0;
  snapshot.shape[0] = '..';
  assert.equal(game.score, 0);
  assert.equal(game.over, false);
  assert.deepEqual(game.active, original);
  assert.deepEqual(game.visibleBoard(), board);
  assert.deepEqual(withPieces('O').active, original);
});

test('movement and rotation respect walls and the locked stack', () => {
  const game = withPieces('T', fixture({4: '...Z......'}));
  game.rotate();
  assert.deepEqual(game.visibleBoard().slice(0, 3).map(row => row.join('')),
    ['....T.....', '....TT....', '....T.....']);
  for (let i = 0; i < 4; i++) assert.equal(game.move(-1, 0), true);
  assert.equal(game.move(-1, 0), false);
  game.rotate();
  assert.deepEqual(game.visibleBoard().slice(0, 3).map(row => row.join('')),
    ['..........', 'TTT.......', '.T........'], 'rotation kicks away from the wall');
  for (let i = 0; i < 3; i++) game.step();
  const board = game.visibleBoard();
  assert.equal(board[4].join(''), 'TTTZ......');
  assert.equal(game.move(1, 0), false);
  assert.deepEqual(game.visibleBoard(), board);
});

test('public movement cannot jump through settled blocks or move diagonally', () => {
  const game = withPieces('O', fixture({2: '....Z.....'}));
  const before = game.active;
  assert.equal(game.move(0, 1), false);
  assert.equal(game.move(0, 3), false);
  assert.equal(game.move(3, 0), false);
  assert.equal(game.move(1, 1), false);
  assert.deepEqual(game.active, before);
});

test('rotation kicks cannot skip across a blocked intermediate position', () => {
  const game = withPieces('T', fixture({
    0: '...J......',
    2: '...JJJJ...',
  }));
  const before = game.active;
  game.rotate();
  assert.deepEqual(game.active, before);

  const clearPath = withPieces('T', fixture({2: '...JJJJ...'}));
  clearPath.rotate();
  assert.equal(clearPath.active.x, before.x - 2);
  assert.deepEqual(clearPath.active.shape, ['.T.', '.TT', '.T.']);
});

test('gravity and soft drop move the piece; gravity locks it at the floor', () => {
  const game = withPieces('O');
  game.step();
  assert.equal(game.visibleBoard()[0][4], '.');
  assert.equal(game.visibleBoard()[1][4], 'O');
  assert.equal(game.score, 0);
  game.step(true);
  assert.equal(game.visibleBoard()[1][4], '.');
  assert.equal(game.visibleBoard()[2][4], 'O');
  assert.equal(game.score, 1);
  for (let y = 2; y < HEIGHT - 2; y++) game.step();
  assert.equal(game.visibleBoard()[HEIGHT - 1][4], 'O');
  game.step();
  assert.deepEqual(game.visibleBoard()[HEIGHT - 1].slice(4, 6), ['O', 'O']);
  assert.equal(game.visibleBoard()[0][4], 'T');
  assert.equal(game.score, 1);
});

test('hard drop clears full rows, shifts the stack, and adds drop and line points', () => {
  const game = withPieces('O', fixture({
    [HEIGHT - 3]: 'L.........',
    [HEIGHT - 2]: 'JJJJ..JJJJ',
    [HEIGHT - 1]: 'JJJJ..JJJJ',
  }));
  game.hardDrop();
  assert.equal(game.score, 2 * (HEIGHT - 2) + 300);
  assert.deepEqual(game.visibleBoard().map(row => row.join('')), fixture({
    0: '....T.....',
    1: '...TTT....',
    [HEIGHT - 1]: 'L.........',
  }));
});

test('a blocked spawn ends the game and freezes further play', () => {
  const game = withPieces('O', fixture({2: '....Z.....'}));
  assert.equal('lock' in game, false);
  game.step();
  assert.equal(game.over, true);
  assert.equal(game.active, null);
  assert.equal('lock' in game, false);
  const board = game.visibleBoard();
  assert.equal(game.move(1, 0), false);
  game.rotate();
  game.step(true);
  game.hardDrop();
  assert.deepEqual(game.visibleBoard(), board);
  assert.equal(game.score, 0);
});
