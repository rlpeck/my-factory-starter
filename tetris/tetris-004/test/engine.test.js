'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { Tetris, WIDTH, HEIGHT } = require('../engine');

// A near-one RNG preserves bag order, so pieces pop as Z, T, S, O, L, J, I.
const game = () => new Tetris({ random: () => 0.99 });

function occupied(board) {
  return board.flat().filter(Boolean).length;
}

test('initializes an empty board and spawns all seven pieces before a repeat', () => {
  const g = game();
  assert.equal(g.board.length, HEIGHT);
  assert.ok(g.board.every(row => row.length === WIDTH));
  assert.equal(occupied(g.board), 0);
  const types = [];
  for (let i = 0; i < 8; i++) {
    types.push(g.active.type);
    assert.equal(g.activeCells().length, 4);
    g.hardDrop();
    for (const row of g.board) row.fill(null);
  }
  assert.deepEqual(types, ['Z', 'T', 'S', 'O', 'L', 'J', 'I', 'Z']);
});

test('movement respects boundaries and locked cells', () => {
  const g = game();
  while (g.move(-1)) {}
  assert.equal(Math.min(...g.activeCells().map(cell => cell.x)), 0);
  g.board[0][2] = 'I';
  assert.equal(g.move(1), false);
  g.board[0][2] = null;
  while (g.move(1)) {}
  assert.equal(Math.max(...g.activeCells().map(cell => cell.x)), WIDTH - 1);
});

test('rotation cycles the shape, kicks off a wall, and rejects blocked positions', () => {
  const g = game();
  const original = g.activeCells();
  assert.equal(g.rotate(), true);
  assert.notDeepEqual(g.activeCells(), original);
  for (let i = 0; i < 3; i++) assert.equal(g.rotate(), true);
  assert.deepEqual(g.activeCells(), original);
  g.rotate();
  while (g.move(-1)) {}
  assert.equal(g.active.x, -1);
  assert.equal(g.rotate(), true);
  assert.equal(g.active.x, 0);

  const after = g.activeCells();
  for (const row of g.board) row.fill('I');
  for (const { x, y } of after) g.board[y][x] = null;
  assert.equal(g.rotate(), false);
  assert.deepEqual(g.activeCells(), after);
});

test('gravity and soft drop advance, then lock and spawn on collision', () => {
  const g = game();
  g.board[4][4] = 'I';
  assert.equal(g.tick(), true);
  assert.equal(g.tick(), true);
  assert.equal(g.active.y, 2);
  assert.equal(g.score, 0);
  assert.equal(g.softDrop(), false);
  assert.equal(g.active.type, 'T');
  assert.equal(occupied(g.board), 5);
  assert.equal(g.score, 0);
  const fresh = game();
  assert.equal(fresh.softDrop(), true);
  assert.equal(fresh.active.y, 1);
  assert.equal(fresh.score, 1);
});

test('hard drop locks, clears four lines, shifts survivors, and awards points', () => {
  const g = game();
  for (let i = 0; i < 6; i++) {
    g.hardDrop();
    for (const row of g.board) row.fill(null);
  }
  assert.equal(g.active.type, 'I');
  assert.equal(g.rotate(), true);
  g.board[HEIGHT - 5][0] = 'I';
  for (let y = HEIGHT - 4; y < HEIGHT; y++) {
    g.board[y].fill('J');
    g.board[y][5] = null;
  }
  const before = g.score;
  assert.equal(g.hardDrop(), HEIGHT - 4);
  assert.equal(g.lines, 4);
  assert.equal(g.score - before, 800 + 2 * (HEIGHT - 4));
  assert.equal(g.board[HEIGHT - 1][0], 'I');
  assert.equal(occupied(g.board), 1);
  assert.equal(g.active.type, 'Z');
});

test('blocked spawn ends the game and disables further actions', () => {
  const g = game();
  // Move the current Z away before placing the spawn blocker.
  g.move(-1);
  g.move(-1);
  g.board[0][4] = 'I';
  g.hardDrop();
  assert.equal(g.gameOver, true);
  assert.deepEqual(g.activeCells(), []);
  const state = JSON.stringify(g.board);
  const score = g.score;
  assert.equal(g.tick(), false);
  assert.equal(g.move(1), false);
  assert.equal(g.rotate(), false);
  assert.equal(g.softDrop(), false);
  assert.equal(g.hardDrop(), 0);
  assert.equal(g.score, score);
  assert.equal(JSON.stringify(g.board), state);
});
