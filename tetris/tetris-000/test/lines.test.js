import test from 'node:test';
import assert from 'node:assert/strict';
import { createBoard, clearLines, dropPiece } from '../src/game.js';
import { renderDisplay } from '../src/display.js';

for (const [count, points] of [[1, 100], [2, 300], [3, 500], [4, 800]]) {
  test(`locking clears ${count} completed line(s) and awards ${points} points`, () => {
    const state = {
      board: createBoard(), score: 50, lines: 2,
      activePiece: { type: 'I', x: 4, y: 16, cells: [[0, 0], [0, 1], [0, 2], [0, 3]] },
    };
    state.board[15][0] = 'T';
    for (let y = 20 - count; y < 20; y++) {
      state.board[y].fill('J');
      state.board[y][4] = null;
    }
    dropPiece(state, () => 0);
    assert.equal(state.score, 50 + points);
    assert.equal(state.lines, 2 + count);
    assert.equal(state.board.length, 20);
    assert.ok(state.board.every(row => row.length === 10 && !row.every(Boolean)));
    assert.equal(state.board[15 + count][0], 'T');
    assert.equal(state.board.flat().filter(Boolean).length, 5 - count);
    assert.equal(state.activePiece.y, 0);
    assert.match(renderDisplay(state), new RegExp(`Score: ${50 + points}`));
    assert.equal(renderDisplay(state).split('\n').length, 24);
  });
}

test('nonadjacent full rows clear together, preserving row order and independent empty rows', () => {
  const state = { board: createBoard() };
  state.board[17].fill('T');
  state.board[19].fill('J');
  state.board[18][1] = 'S';
  state.board[16][2] = 'Z';
  assert.equal(clearLines(state), 2);
  assert.equal(state.board[19][1], 'S');
  assert.equal(state.board[18][2], 'Z');
  assert.equal(state.score, 300);
  assert.equal(state.lines, 2);
  state.board[0][0] = 'I';
  assert.equal(state.board[1][0], null);
});

test('incomplete rows do not clear or change totals', () => {
  const state = { board: createBoard(), score: 100, lines: 1 };
  state.board[19].fill('T');
  state.board[19][9] = null;
  const before = structuredClone(state);
  assert.equal(clearLines(state), 0);
  assert.deepEqual(state, before);
});
