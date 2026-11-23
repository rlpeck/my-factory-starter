import test from 'node:test';
import assert from 'node:assert/strict';
import { TETROMINOES, spawnPiece, rotatePiece, canPlace } from '../src/pieces.js';
import { createGame, rotate } from '../src/game.js';

const board = () => Array.from({ length: 20 }, () => Array(10).fill(null));

test('all seven shapes return to their original state after four turns', () => {
  Object.keys(TETROMINOES).forEach((type, index) => {
    const piece = spawnPiece(() => (index + 0.5) / 7);
    const original = structuredClone(piece);
    for (let turn = 0; turn < 4; turn++) {
      assert.equal(rotatePiece(piece), true, type);
      assert.equal(canPlace(piece), true);
    }
    assert.deepEqual(piece, original);
  });
});

test('rotation turns clockwise and adjusts at both walls', () => {
  const piece = spawnPiece(() => 0); // I
  assert.equal(rotatePiece(piece), true);
  assert.deepEqual(piece.cells, [[3, 0], [3, 1], [3, 2], [3, 3]]);
  piece.x = -3;
  assert.equal(rotatePiece(piece), true);
  assert.equal(piece.x, 0);
  assert.equal(canPlace(piece), true);
  rotatePiece(piece);
  piece.x = 8;
  assert.equal(rotatePiece(piece), true);
  assert.equal(piece.x, 6);
  assert.equal(canPlace(piece), true);
});

test('rotation can adjust around a settled block without modifying the board', () => {
  const piece = spawnPiece(() => 2.5 / 7); // T
  const settled = board();
  settled[2][4] = 'O';
  const original = structuredClone(settled);
  assert.equal(rotatePiece(piece, settled), true);
  assert.equal(piece.x, 2);
  assert.equal(canPlace(piece, settled), true);
  assert.deepEqual(settled, original);
});

test('blocked rotations and floor collisions leave the piece unchanged', () => {
  const piece = spawnPiece(() => 0);
  piece.y = 18;
  const original = structuredClone(piece);
  assert.equal(rotatePiece(piece), false);
  assert.deepEqual(piece, original);
  piece.y = 0;
  const settled = board();
  settled[2].fill('O');
  const before = structuredClone(piece);
  assert.equal(rotatePiece(piece, settled), false);
  assert.deepEqual(piece, before);
});

test('stopped games cannot rotate', () => {
  const game = createGame(() => 0);
  game.stopped = true;
  const original = structuredClone(game.activePiece);
  assert.equal(rotate(game), false);
  assert.deepEqual(game.activePiece, original);
});
