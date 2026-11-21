import test from 'node:test';
import assert from 'node:assert/strict';
import { restartGame, moveHorizontal, rotatePiece, hardDrop, canPlace } from '../src/game.js';
import { createPiece, TETROMINOES } from '../src/pieces.js';

const randomFor = index => () => (index + 0.5) / 7;

for (const [index, type] of Object.keys(TETROMINOES).entries()) {
  test(`${type}: move, rotate, lock and spawn preserve board and piece invariants`, () => {
    const state = {};
    restartGame(state, randomFor(index));
    assert.equal(moveHorizontal(state, -1), true);
    assert.equal(rotatePiece(state), true);
    assert.equal(moveHorizontal(state, 1), true);
    const landed = structuredClone(state.activePiece);
    while (canPlace(state.board, { ...landed, y: landed.y + 1 })) landed.y++;
    let draws = 0;
    assert.equal(hardDrop(state, () => { draws++; return randomFor(index)(); }), true);
    assert.equal(draws, 1, 'locking draws exactly one new piece');
    assert.equal(state.gameOver, false);
    assert.deepEqual(state.activePiece, createPiece(randomFor(index)));
    assert.equal(state.board.flat().filter(Boolean).length, 4);
    for (const [dx, dy] of landed.cells) {
      assert.equal(state.board[landed.y + dy][landed.x + dx], type);
    }
    assert.equal(canPlace(state.board, state.activePiece), true);
    assert.equal(state.score, 0);
    assert.equal(state.lines, 0);
  });

  test(`${type}: any occupied spawn cell ends the game without overwriting it`, () => {
    const next = createPiece(randomFor(index));
    for (const [dx, dy] of next.cells) {
      const state = {};
      restartGame(state, randomFor(1)); // O locks away from the spawn obstruction.
      state.activePiece.y = 18;
      state.board[next.y + dy][next.x + dx] = 'J';
      hardDrop(state, randomFor(index));
      assert.equal(state.gameOver, true);
      assert.equal(state.activePiece, null);
      assert.equal(state.board[next.y + dy][next.x + dx], 'J');
      assert.equal(state.board.flat().filter(Boolean).length, 5);
    }
  });
}

test('line removal happens before checking whether the next spawn is blocked', () => {
  const state = {};
  restartGame(state, randomFor(1));
  state.activePiece.y = 18;
  state.board[0].fill('T');
  hardDrop(state, randomFor(0));
  assert.equal(state.lines, 1);
  assert.equal(state.score, 100);
  assert.equal(state.gameOver, false);
  assert.equal(state.activePiece.type, 'I');
  assert.equal(canPlace(state.board, state.activePiece), true);
  assert.ok(state.board[0].every(cell => cell === null));
});
