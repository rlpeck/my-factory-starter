import test from 'node:test';
import assert from 'node:assert/strict';
import { movePiece, spawnPiece, TETROMINOES } from '../src/pieces.js';

test('every shape moves horizontally and stops at both walls', () => {
  Object.keys(TETROMINOES).forEach((_, index) => {
    const piece = spawnPiece(() => (index + 0.5) / 7);
    const initialX = piece.x;
    const cells = structuredClone(piece.cells);
    assert.equal(movePiece(piece, -1), true);
    assert.equal(piece.x, initialX - 1);
    assert.equal(movePiece(piece, 1), true);
    assert.equal(piece.x, initialX);
    while (movePiece(piece, -1)) {}
    assert.equal(Math.min(...piece.cells.map(([x]) => piece.x + x)), 0);
    assert.equal(movePiece(piece, -1), false);
    while (movePiece(piece, 1)) {}
    assert.equal(Math.max(...piece.cells.map(([x]) => piece.x + x)), 9);
    assert.equal(movePiece(piece, 1), false);
    assert.equal(piece.y, 0);
    assert.deepEqual(piece.cells, cells);
  });
});
