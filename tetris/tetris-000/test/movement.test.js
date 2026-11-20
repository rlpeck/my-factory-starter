import test from 'node:test';
import assert from 'node:assert/strict';
import { createBoard, moveHorizontal } from '../src/game.js';
import { createPiece, TETROMINOES } from '../src/pieces.js';
import { BOARD_WIDTH, renderDisplay } from '../src/display.js';

function game(typeIndex = 0) {
  return { board: createBoard(), activePiece: createPiece(() => (typeIndex + 0.5) / 7) };
}

test('left and right movement changes position without changing board or shape', () => {
  const state = game();
  const before = structuredClone(state);
  assert.equal(moveHorizontal(state, -1), true);
  assert.equal(state.activePiece.x, before.activePiece.x - 1);
  assert.equal(moveHorizontal(state, 1), true);
  assert.deepEqual(state, before);
});

test('all shapes stop at both board boundaries', () => {
  Object.keys(TETROMINOES).forEach((_, index) => {
    const state = game(index);
    while (moveHorizontal(state, -1)) {}
    assert.equal(state.activePiece.x, 0);
    const left = structuredClone(state);
    assert.equal(moveHorizontal(state, -1), false);
    assert.deepEqual(state, left);
    while (moveHorizontal(state, 1)) {}
    const width = Math.max(...state.activePiece.cells.map(([x]) => x)) + 1;
    assert.equal(state.activePiece.x, BOARD_WIDTH - width);
    assert.equal(moveHorizontal(state, 1), false);
  });
});

test('occupied cells block movement in either direction on any piece row', () => {
  for (const direction of [-1, 1]) {
    const state = game(1); // O piece, two rows
    state.activePiece.y = 5;
    const { x, y } = state.activePiece;
    state.board[y + 1][direction === -1 ? x - 1 : x + 2] = 'T';
    const before = structuredClone(state);
    assert.equal(moveHorizontal(state, direction), false);
    assert.deepEqual(state, before);
    state.board[y + 1].fill(null);
    assert.equal(moveHorizontal(state, direction), true);
  }
});

test('settled cells render alongside the active piece in 24 rows', () => {
  const state = game();
  state.board[19][0] = 'T';
  const rows = renderDisplay(state).split('\n');
  assert.equal(rows.length, 24);
  assert.equal(rows[21].slice(1, 3), '[]');
  assert.equal((rows.join('\n').match(/\[\]/g) ?? []).length, 5);
  assert.match(rows[23], /Left\/Right/);
});
