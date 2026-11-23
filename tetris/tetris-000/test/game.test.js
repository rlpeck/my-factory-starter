import test from 'node:test';
import assert from 'node:assert/strict';
import { createGame, move, step } from '../src/game.js';
import { renderBoard } from '../src/display.js';

const squareGame = () => createGame(() => 1.5 / 7);

test('falling and soft drop move a piece one row at a time', () => {
  const game = squareGame();
  assert.equal(step(game), true);
  assert.equal(game.activePiece.y, 1);
  assert.equal(game.board.flat().filter(Boolean).length, 0);
});

test('floor contact locks the piece and spawns another', () => {
  const game = squareGame();
  for (let i = 0; i < 18; i++) step(game);
  assert.equal(game.activePiece.y, 18);
  step(game);
  assert.equal(game.activePiece.y, 0);
  assert.deepEqual(game.board[19].slice(4, 6), ['O', 'O']);
  assert.equal(game.board.flat().filter(Boolean).length, 4);
});

test('settled blocks prevent sideways movement and downward movement', () => {
  const game = squareGame();
  game.board[0][6] = 'T';
  assert.equal(move(game, 1), false);
  assert.equal(game.activePiece.x, 4);
  game.board[2][4] = 'T';
  step(game);
  assert.equal(game.board[0][4], 'O');
  assert.equal(game.board[1][5], 'O');
  assert.equal(game.board[2][4], 'T');
  assert.equal(game.stopped, true);
  const board = structuredClone(game.board);
  assert.equal(step(game), false);
  assert.equal(move(game, -1), false);
  assert.deepEqual(game.board, board);
});

test('settled blocks retain their color and the display stays compact', () => {
  const game = squareGame();
  game.board[19][0] = 'T';
  const display = renderBoard(game.activePiece, game.board);
  assert.ok(display.includes('\x1b[95m██'));
  assert.equal(display.split('\n').length, 23);
  assert.ok(display.includes('↓: soft drop'));
});
