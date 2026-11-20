import test from 'node:test';
import assert from 'node:assert/strict';
import { createBoard, canPlace, rotatePiece } from '../src/game.js';
import { createPiece, TETROMINOES } from '../src/pieces.js';
import { renderDisplay } from '../src/display.js';

function game(index = 0) {
  return { board: createBoard(), activePiece: createPiece(() => (index + 0.5) / 7) };
}

test('all seven shapes rotate safely and return to their initial state after four turns', () => {
  Object.keys(TETROMINOES).forEach((_, index) => {
    const state = game(index);
    const before = structuredClone(state);
    for (let turn = 0; turn < 4; turn++) {
      assert.equal(rotatePiece(state), true);
      assert.equal(canPlace(state.board, state.activePiece), true);
      assert.equal(state.activePiece.cells.length, 4);
      assert.equal(new Set(state.activePiece.cells.map(String)).size, 4);
    }
    assert.deepEqual(state, before);
  });
});

test('I rotates clockwise and O stays unchanged', () => {
  const state = game();
  assert.equal(rotatePiece(state), true);
  assert.deepEqual(state.activePiece.cells, [[0, 0], [0, 1], [0, 2], [0, 3]]);
  const square = game(1);
  const before = structuredClone(square);
  assert.equal(rotatePiece(square), true);
  assert.deepEqual(square, before);
});

test('rotations crossing right edge or floor are rejected without mutation', () => {
  const right = game();
  rotatePiece(right);
  right.activePiece.x = 9;
  const bottom = game();
  bottom.activePiece.y = 19;
  for (const state of [right, bottom]) {
    assert.equal(canPlace(state.board, state.activePiece), true);
    const before = structuredClone(state);
    assert.equal(rotatePiece(state), false);
    assert.deepEqual(state, before);
  }
});

test('settled cells block rotation, but unrelated cells do not', () => {
  const state = game();
  const { x, y } = state.activePiece;
  state.board[y + 2][x] = 'T';
  const before = structuredClone(state);
  assert.equal(rotatePiece(state), false);
  assert.deepEqual(state, before);
  state.board[y + 2][x] = null;
  state.board[19][9] = 'T';
  assert.equal(rotatePiece(state), true);
});

test('rotation works at left edge, handles no active piece, and keeps display in 24 rows', () => {
  const state = game();
  state.activePiece.x = 0;
  assert.equal(rotatePiece(state), true);
  const rows = renderDisplay(state).split('\n');
  assert.equal(rows.length, 24);
  assert.match(rows[23], /Rotate: Up/);
  assert.equal(rotatePiece({ board: createBoard(), activePiece: null }), false);
});
