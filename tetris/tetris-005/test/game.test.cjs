'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { Game, WIDTH, HEIGHT, GRAVITY_MS } = require('../src/game.cjs');

const newGame = () => new Game({ random: () => 0.999 });

test('starts with an empty 10×20 board and deals all seven pieces in a bag', () => {
  const game = newGame();
  assert.equal(game.board.length, 20);
  assert.ok(game.board.every(row => row.length === 10 && row.every(cell => cell === null)));
  const types = [];
  for (let i = 0; i < 7; i++) {
    assert.equal(game.active.cells.length, 4);
    assert.equal(new Set(game.active.cells.map(String)).size, 4);
    types.push(game.active.type);
    game.hardDrop();
  }
  assert.deepEqual(types.sort(), ['I', 'J', 'L', 'O', 'S', 'T', 'Z']);
});

test('horizontal movement stops at either wall and at locked cells', () => {
  const game = newGame();
  game.board[1][2] = 'O';
  assert.equal(game.moveLeft(), false);
  game.board[1][2] = null;
  while (game.moveLeft()) {}
  assert.equal(game.active.x, 0);
  assert.equal(game.moveLeft(), false);
  while (game.moveRight()) {}
  assert.equal(game.active.x, WIDTH - 3);
  assert.equal(game.moveRight(), false);
});

test('rotation cycles through four orientations, kicks at walls, and respects locked cells', () => {
  const game = newGame();
  const initial = game.active;
  assert.equal(game.rotate(), true);
  assert.notDeepEqual(game.active.cells, initial.cells);
  for (let i = 0; i < 3; i++) assert.equal(game.rotate(), true);
  assert.deepEqual(game.active, initial);

  game.board[2].fill('I');
  assert.equal(game.rotate(), false);
  assert.deepEqual(game.active, initial);
  game.board[2].fill(null);
  assert.equal(game.rotate(), true);
  while (game.moveLeft()) {}
  assert.equal(game.active.x, -1);
  assert.equal(game.rotate(), true);
  assert.equal(game.active.x, 0);
});

test('elapsed time moves the piece without points and locks it when blocked', () => {
  const game = newGame();
  game.board[4][3] = 'Z';
  game.advance(GRAVITY_MS - 1);
  assert.equal(game.active.y, 0);
  game.advance(1);
  assert.equal(game.active.y, 1);
  game.advance(GRAVITY_MS * 2);
  assert.equal(game.board[3][3], 'L');
  assert.equal(game.board[4][3], 'Z');
  assert.equal(game.active.type, 'J');
  assert.equal(game.active.y, 0);
  assert.equal(game.score, 0);
  game.advance(GRAVITY_MS - 1);
  assert.equal(game.active.y, 0);
});

test('soft drop awards one point per cell and locks on a failed step', () => {
  const game = newGame();
  for (let i = 0; i < HEIGHT - 2; i++) assert.equal(game.softDrop(), true);
  assert.equal(game.board[HEIGHT - 1][3], null);
  assert.equal(game.softDrop(), false);
  assert.equal(game.board[HEIGHT - 1][3], 'L');
  assert.equal(game.active.type, 'J');
  assert.equal(game.score, HEIGHT - 2);
});

test('hard drop locks immediately, clearing a completed row and shifting survivors down', () => {
  const game = newGame();
  game.board[HEIGHT - 1].fill('T');
  game.board[HEIGHT - 1].fill(null, 3, 6);
  assert.equal(game.hardDrop(), HEIGHT - 2);
  assert.equal(game.score, 2 * (HEIGHT - 2) + 100);
  assert.equal(game.board.length, HEIGHT);
  assert.ok(game.board[0].every(cell => cell === null));
  assert.deepEqual(game.board[HEIGHT - 1], [null, null, null, null, null, 'L', null, null, null, null]);
  assert.equal(game.active.type, 'J');
});

test('line clear points depend on the number of rows completed together', () => {
  for (const [count, points] of [[2, 300], [3, 500], [4, 800]]) {
    const game = newGame();
    for (let i = 0; i < 6; i++) game.hardDrop();
    assert.equal(game.active.type, 'I');
    assert.equal(game.rotate(), true);
    while (game.moveRight()) {}
    for (let y = HEIGHT - count; y < HEIGHT; y++) {
      game.board[y].fill('O', 0, WIDTH - 1);
      game.board[y][WIDTH - 1] = null;
    }
    const previous = game.score;
    assert.equal(game.hardDrop(), HEIGHT - 4);
    assert.equal(game.score - previous, 2 * (HEIGHT - 4) + points);
    assert.equal(game.board.length, HEIGHT);
    assert.ok(game.board.slice(0, count).every(row => row.every(cell => cell === null)));
  }
});

test('a blocked spawn ends the game and further input cannot change it', () => {
  const game = newGame();
  game.board[0][3] = 'S'; // Blocks J at spawn but not the opening L.
  game.hardDrop();
  assert.equal(game.gameOver, true);
  assert.equal(game.active, null);
  const snapshot = JSON.stringify([game.board, game.score]);
  assert.equal(game.moveLeft(), false);
  assert.equal(game.moveRight(), false);
  assert.equal(game.rotate(), false);
  assert.equal(game.softDrop(), false);
  assert.equal(game.hardDrop(), 0);
  game.advance(GRAVITY_MS * HEIGHT);
  assert.equal(JSON.stringify([game.board, game.score]), snapshot);
});
