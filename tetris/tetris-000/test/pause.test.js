import test from 'node:test';
import assert from 'node:assert/strict';
import { restartGame, togglePause, moveHorizontal, rotatePiece, dropPiece, hardDrop } from '../src/game.js';
import { renderDisplay } from '../src/display.js';

test('pause freezes all piece actions and resume allows gravity again', () => {
  const state = {};
  restartGame(state);
  assert.equal(togglePause(state), true);
  const snapshot = structuredClone(state);
  for (const action of [s => moveHorizontal(s, -1), s => moveHorizontal(s, 1), rotatePiece, dropPiece, hardDrop]) {
    assert.equal(action(state), false);
    assert.deepEqual(state, snapshot);
  }
  togglePause(state);
  assert.equal(state.paused, false);
  assert.equal(dropPiece(state), true);
});

test('game over cannot be paused; restart clears pause', () => {
  const state = { gameOver: true, paused: false };
  assert.equal(togglePause(state), false);
  assert.equal(state.paused, false);
  state.paused = true;
  restartGame(state);
  assert.equal(state.paused, false);
});

test('pause status and controls stay within 24 rows and 80 columns', () => {
  for (const paused of [false, true]) {
    const display = renderDisplay({ paused });
    const rows = display.split('\n');
    assert.equal(rows.length, 24);
    assert.ok(rows.every(row => row.length <= 80));
    assert.match(rows[23], paused ? /Resume: P/ : /P Pause/);
    if (paused) assert.match(rows[0], /PAUSED/);
  }
});
