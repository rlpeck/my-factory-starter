import test from 'node:test';
import assert from 'node:assert/strict';
import { createGame, fallDelay, hardDrop } from '../src/game.js';
import { renderBoard } from '../src/display.js';

test('hard drop locks on the floor and promotes the preview', () => {
  const game = createGame(() => 1.5 / 7);
  const next = game.nextPiece;
  assert.equal(hardDrop(game), true);
  assert.equal(game.activePiece, next);
  assert.notEqual(game.nextPiece, next);
  assert.equal(game.activePiece.y, 0);
  assert.deepEqual(game.board[19].slice(4, 6), ['O', 'O']);
  hardDrop(game);
  assert.deepEqual(game.board[17].slice(4, 6), ['O', 'O']);
  game.stopped = true;
  assert.equal(hardDrop(game), false);
});

test('hard drop clears lines and increases gravity speed at ten lines', () => {
  const game = createGame(() => 1.5 / 7);
  game.lines = 9;
  game.board[19].fill('T');
  game.board[19][4] = game.board[19][5] = null;
  const before = fallDelay(game);
  hardDrop(game);
  assert.equal(game.lines, 10);
  assert.equal(game.score, 100);
  assert.ok(fallDelay(game) < before);
  game.lines = 10000;
  assert.equal(fallDelay(game), 100);
});

test('preview and hard drop controls fit within the existing display', () => {
  for (let i = 0; i < 7; i++) {
    const game = createGame(() => (i + 0.5) / 7);
    const display = renderBoard(game.activePiece, game.board, game);
    assert.equal(display.split('\n').length, 23);
    assert.ok(display.includes(`Next: ${game.nextPiece.type}`));
    assert.ok(display.includes('Space: hard drop'));
    assert.ok(display.includes('Level: 1'));
  }
});
