import test from 'node:test';
import assert from 'node:assert/strict';
import { restartGame, dropPiece, hardDrop, moveHorizontal, rotatePiece } from '../src/game.js';
import { renderDisplay } from '../src/display.js';

const randomO = () => 1.5 / 7;

test('blocked spawning ends play without changing the existing stack', () => {
  const state = {};
  restartGame(state, randomO);
  state.activePiece.y = 18;
  state.board[0][4] = 'T';
  dropPiece(state, randomO);
  assert.equal(state.gameOver, true);
  assert.equal(state.activePiece, null);
  assert.equal(state.board[0][4], 'T');
  const before = structuredClone(state);
  for (const action of [dropPiece, hardDrop, rotatePiece, s => moveHorizontal(s, 1)]) {
    assert.equal(action(state), false);
    assert.deepEqual(state, before);
  }
  const rows = renderDisplay(state).split('\n');
  assert.equal(rows.length, 24);
  assert.match(rows[0], /GAME OVER/);
  assert.match(rows[23], /Restart: R/);
});

test('restart resets the board, piece, score, lines and game-over status', () => {
  const state = { gameOver: true, score: 800, lines: 10 };
  restartGame(state, randomO);
  assert.equal(state.gameOver, false);
  assert.equal(state.score, 0);
  assert.equal(state.lines, 0);
  assert.ok(state.board.flat().every(cell => cell === null));
  assert.equal(state.activePiece.type, 'O');
  assert.equal(state.activePiece.y, 0);
  assert.equal(dropPiece(state), true);
  assert.equal(state.gameOver, false);
});
