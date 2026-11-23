import test from 'node:test';
import assert from 'node:assert/strict';
import { createGame, hardDrop, move, restart, rotate, step, togglePause } from '../src/game.js';
import { renderBoard } from '../src/display.js';

const squareGame = () => createGame(() => 1.5 / 7);

test('pause freezes every gameplay action and resume allows falling', () => {
  const game = squareGame();
  assert.equal(togglePause(game), true);
  const before = JSON.stringify(game);
  for (const action of [step, hardDrop, rotate, g => move(g, 1)]) {
    assert.equal(action(game), false);
    assert.equal(JSON.stringify(game), before);
  }
  assert.equal(togglePause(game), true);
  assert.equal(step(game), true);
  assert.equal(game.activePiece.y, 1);
});

test('blocked spawn ends play and restart resets all gameplay state', () => {
  const game = squareGame();
  game.board[0][4] = 'T';
  game.activePiece.y = 18;
  step(game);
  assert.equal(game.stopped, true);
  assert.equal(game.activePiece, null);
  assert.equal(togglePause(game), false);
  for (const action of [step, hardDrop, rotate, g => move(g, -1)]) {
    assert.equal(action(game), false);
  }
  game.score = 800;
  game.lines = 10;
  restart(game);
  assert.deepEqual(game, createGame(game.random));
  togglePause(game);
  restart(game);
  assert.equal(game.paused, false);
  assert.equal(step(game), true);
});

test('pause and game-over messages fit within the existing display', () => {
  const game = squareGame();
  for (const status of ['paused', 'stopped']) {
    game.paused = false;
    game[status] = true;
    const rows = renderBoard(game.activePiece, game.board, game).split('\n');
    assert.equal(rows.length, 23);
    assert.match(rows.join('\n'), status === 'paused' ? /PAUSED/ : /GAME OVER/);
    assert.match(rows.join('\n'), /R: restart/);
    assert.match(rows.join('\n'), /P: pause \/ resume/);
  }
});
