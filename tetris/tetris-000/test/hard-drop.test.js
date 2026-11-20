import test from 'node:test';
import assert from 'node:assert/strict';
import { createBoard, hardDrop } from '../src/game.js';
import { createPiece } from '../src/pieces.js';
import { getLevel, getFallInterval } from '../src/progression.js';
import { renderDisplay } from '../src/display.js';

const randomO = () => 1.5 / 7;
const game = () => ({ board: createBoard(), activePiece: createPiece(randomO) });

test('hard drop locks at the floor and spawns exactly once', () => {
  const state = game();
  let spawns = 0;
  assert.equal(hardDrop(state, () => { spawns++; return randomO(); }), true);
  assert.equal(spawns, 1);
  assert.equal(state.board[18][4], 'O');
  assert.equal(state.board[19][5], 'O');
  assert.equal(state.board.flat().filter(Boolean).length, 4);
  assert.deepEqual(state.activePiece, createPiece(randomO));
});

test('hard drop stops above occupied cells, including when already grounded', () => {
  for (const y of [0, 6]) {
    const state = game();
    state.activePiece.y = y;
    state.board[8][4] = 'T';
    hardDrop(state, randomO);
    assert.equal(state.board[6][4], 'O');
    assert.equal(state.board[7][5], 'O');
    assert.equal(state.board[8][4], 'T');
  }
  assert.equal(hardDrop({ board: createBoard(), activePiece: null }), false);
});

test('hard drop clears lines and advances level at ten lines', () => {
  const state = { ...game(), lines: 9, score: 0 };
  state.board[19].fill('T');
  state.board[19][4] = state.board[19][5] = null;
  hardDrop(state, randomO);
  assert.equal(state.lines, 10);
  assert.equal(state.score, 100);
  assert.equal(getLevel(state), 2);
  assert.equal(getFallInterval(state), 900);
  const rows = renderDisplay(state).split('\n');
  assert.equal(rows.length, 24);
  assert.match(rows[0], /Level: 2/);
  assert.match(rows[23], /Space: Hard/);
});

test('gravity increases every ten lines and has a safe minimum interval', () => {
  assert.equal(getLevel(), 1);
  assert.equal(getFallInterval({ lines: 9 }), 1000);
  assert.equal(getFallInterval({ lines: 20 }), 800);
  assert.equal(getFallInterval({ lines: 1000 }), 100);
});
