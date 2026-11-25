import assert from 'node:assert/strict';
import test from 'node:test';
import { Game } from '../src/engine.js';
import { FRAME_HEIGHT, FRAME_WIDTH, renderFrame } from '../src/renderer.js';

const visible = text => text.replace(/\x1b\[\d+m/g, '');

function checkLayout(frame) {
  const rows = visible(frame).split('\n');
  assert.equal(FRAME_HEIGHT, 24);
  assert.equal(rows.length, 24);
  assert.ok(rows.every(row => row.length <= FRAME_WIDTH));
  assert.equal(rows[0], '┌────────────────────┐');
  assert.equal(rows[21], '└────────────────────┘');
  assert.match(rows[23], /←\/→ Move.*Space.*R Restart.*Q Quit/);
  return rows;
}

test('renders active and locked pieces in color without mutating the board', () => {
  const game = new Game(() => 0); // I piece
  game.board[19][0] = 'Z';
  game.score = 42;
  const before = game.board.map(row => [...row]);
  const frame = renderFrame(game);
  const rows = checkLayout(frame);
  assert.match(frame, /\x1b\[96m██\x1b\[0m/);
  assert.match(frame, /\x1b\[91m██\x1b\[0m/);
  assert.equal(rows[2], '│      ████████      │');
  assert.equal(rows[20], '│██                  │');
  assert.equal(rows[22], 'Score: 42');
  assert.deepEqual(game.board, before);
});

test('renders the game-over message on the score row without adding a row', () => {
  const game = new Game(() => 0);
  game.board[0][3] = 'J'; // Blocks the next spawn.
  game.hardDrop();
  assert.equal(game.gameOver, true);
  const rows = checkLayout(renderFrame(game));
  assert.equal(rows[22], `Score: ${game.score}  GAME OVER`);
});
