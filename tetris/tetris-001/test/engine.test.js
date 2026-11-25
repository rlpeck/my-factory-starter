import assert from 'node:assert/strict';
import test from 'node:test';
import { Game, HEIGHT, WIDTH, pieceCells } from '../src/engine.js';

const lockedCells = game => game.board.flat().filter(Boolean);

test('starts with an empty 10×20 board and draws two shuffled seven-piece bags', () => {
  const game = new Game(() => 0);
  assert.equal(game.board.length, HEIGHT);
  assert.ok(game.board.every(row => row.length === WIDTH));
  assert.deepEqual(lockedCells(game), []);
  for (let bag = 0; bag < 2; bag++) {
    const pieces = [];
    for (let i = 0; i < 7; i++) {
      pieces.push(game.active.type);
      assert.equal(pieceCells(game.active).length, 4);
      game.hardDrop();
      // Isolate the draw order from stack height.
      for (const row of game.board) row.fill(null);
    }
    assert.deepEqual([...pieces].sort(), [...'IJLOSTZ']);
    assert.notDeepEqual(pieces, [...'ZTSOLJI']);
  }
});

test('movement stops at the wall and at locked cells', () => {
  const game = new Game(() => 0); // I piece
  while (game.move(-1)) { /* move to left wall */ }
  assert.equal(game.active.x, 0);
  assert.equal(game.move(-1), false);
  game.board[1][4] = 'T';
  assert.equal(game.move(1), false);
  assert.equal(game.active.x, 0);
});

test('rotation kicks off a wall, and rejects a rotation blocked in every column', () => {
  const game = new Game(() => 0);
  assert.equal(game.rotate(), true);
  while (game.move(-1)) { /* move vertical piece to left wall */ }
  assert.equal(game.active.x, -2);
  assert.equal(game.rotate(-1), true);
  assert.equal(game.active.x, 0);
  assert.equal(game.active.rotation, 0);
  game.board[2].fill('Z');
  const before = game.active;
  assert.equal(game.rotate(), false);
  assert.equal(game.active, before);
});

test('gravity and soft drop descend; a blocked gravity tick locks and spawns', () => {
  const game = new Game(() => 0);
  game.tick();
  assert.equal(game.active.y, 1);
  assert.equal(game.score, 0);
  game.softDrop();
  assert.equal(game.active.y, 2);
  assert.equal(game.score, 1);
  game.board[4][3] = 'J';
  game.tick();
  assert.equal(game.active.y, 0);
  assert.notEqual(game.active.type, 'I');
  assert.deepEqual(game.board[3].slice(3, 7), [...'IIII']);
  assert.equal(game.score, 1);
});

test('hard drop clears four rows, shifts the stack, and scores drop plus lines', () => {
  const game = new Game(() => 0);
  game.rotate();
  for (let y = 16; y < HEIGHT; y++) {
    game.board[y].fill('J');
    game.board[y][5] = null;
  }
  game.board[15][0] = 'Z';
  game.hardDrop();
  assert.equal(game.lines, 4);
  assert.equal(game.score, 800 + 2 * 16);
  assert.deepEqual(lockedCells(game), ['Z']);
  assert.equal(game.board[19][0], 'Z');
  assert.equal(game.board.length, HEIGHT);
});

test('a blocked spawn ends the game and further inputs do nothing', () => {
  const game = new Game(() => 0);
  game.board[0][3] = 'J'; // Blocks the Z that follows the I.
  game.hardDrop();
  assert.equal(game.gameOver, true);
  assert.equal(game.active, null);
  const board = game.board.map(row => [...row]);
  const score = game.score;
  game.tick();
  game.softDrop();
  game.hardDrop();
  assert.equal(game.move(1), false);
  assert.equal(game.rotate(), false);
  assert.deepEqual(game.board, board);
  assert.equal(game.score, score);
});
