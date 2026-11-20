import test from 'node:test';
import assert from 'node:assert/strict';
import { createBoard, dropPiece } from '../src/game.js';
import { createPiece, TETROMINOES } from '../src/pieces.js';

const randomO = () => 1.5 / 7;

function game(random = randomO) {
  return { board: createBoard(), activePiece: createPiece(random) };
}

test('a drop descends one row without changing the board or shape', () => {
  const state = game();
  const before = structuredClone(state);
  assert.equal(dropPiece(state), true);
  assert.deepEqual(state.activePiece, { ...before.activePiece, y: 1 });
  assert.deepEqual(state.board, before.board);
});

test('every shape locks at the floor and spawns a fresh piece', () => {
  Object.keys(TETROMINOES).forEach((_, index) => {
    const state = game(() => (index + 0.5) / 7);
    const piece = state.activePiece;
    const height = Math.max(...piece.cells.map(([, y]) => y)) + 1;
    for (let i = 0; i < 20 - height; i++) dropPiece(state);
    assert.equal(state.board.flat().filter(Boolean).length, 0);
    const landed = structuredClone(state.activePiece);
    dropPiece(state, randomO);
    for (const [dx, dy] of landed.cells) {
      assert.equal(state.board[landed.y + dy][landed.x + dx], landed.type);
    }
    assert.equal(state.board.flat().filter(Boolean).length, 4);
    assert.deepEqual(state.activePiece, createPiece(randomO));
  });
});

test('soft drop locks against a stack without overwriting occupied cells', () => {
  const state = game();
  const x = state.activePiece.x;
  state.activePiece.y = 7;
  state.board[9][x + 1] = 'T';
  dropPiece(state, randomO);
  assert.equal(state.board[9][x + 1], 'T');
  assert.equal(state.board[8][x], 'O');
  assert.equal(state.board.flat().filter(Boolean).length, 5);
  assert.equal(state.activePiece.y, 0);
});

test('a blocked spawn does not overwrite the stack or allow further drops', () => {
  const state = game();
  state.activePiece.y = 18;
  state.board[0][4] = 'T';
  dropPiece(state, randomO);
  assert.equal(state.activePiece, null);
  const before = structuredClone(state);
  assert.equal(dropPiece(state), false);
  assert.deepEqual(state, before);
});
