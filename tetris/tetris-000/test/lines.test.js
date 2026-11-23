import test from 'node:test';
import assert from 'node:assert/strict';
import { createGame, step } from '../src/game.js';
import { renderBoard } from '../src/display.js';

for (const [count, award] of [[1, 100], [2, 300], [3, 500], [4, 800]]) {
  test(`clearing ${count} rows awards ${award} points and shifts blocks down`, () => {
    const game = createGame(() => 0);
    game.score = 100;
    game.lines = 1;
    // A vertical I completes the bottom rows.
    game.activePiece = {
      type: 'I', x: 9, y: 16,
      cells: [[0, 0], [0, 1], [0, 2], [0, 3]],
    };
    for (let y = 20 - count; y < 20; y++) {
      game.board[y].fill('T', 0, 9);
    }
    game.board[15][0] = 'J';
    step(game);
    assert.equal(game.lines, 1 + count);
    assert.equal(game.score, 100 + award);
    assert.equal(game.board.length, 20);
    assert.ok(game.board.every(row => row.length === 10));
    assert.equal(game.board[15 + count][0], 'J');
    assert.ok(game.board.slice(0, count).every(row => row.every(cell => cell === null)));
    assert.notEqual(game.board[0], game.board[1]);
    assert.equal(game.board.flat().filter(Boolean).length, 5 - count);
    assert.equal(game.activePiece.y, 0);
    const display = renderBoard(game.activePiece, game.board, game);
    assert.ok(display.includes(`Score: ${100 + award}`));
    assert.ok(display.includes(`Lines: ${1 + count}`));
    assert.equal(display.split('\n').length, 23);
  });
}

test('locking without a full row leaves totals unchanged', () => {
  const game = createGame(() => 0);
  game.activePiece.y = 19;
  step(game);
  assert.equal(game.score, 0);
  assert.equal(game.lines, 0);
  assert.equal(game.board.flat().filter(Boolean).length, 4);
});

test('non-adjacent full rows clear together while partial rows retain their order', () => {
  const game = createGame(() => 0);
  game.board[17].fill('T');
  game.board[19].fill('T', 0, 6);
  game.board[18][0] = 'J';
  game.activePiece.x = 6;
  game.activePiece.y = 19;
  step(game);
  assert.equal(game.lines, 2);
  assert.equal(game.score, 300);
  assert.equal(game.board[19][0], 'J');
  assert.equal(game.board.flat().filter(Boolean).length, 1);
});
