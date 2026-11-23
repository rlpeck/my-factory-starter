import test from 'node:test';
import assert from 'node:assert/strict';
import { TETROMINOES, spawnPiece } from '../src/pieces.js';
import { renderBoard } from '../src/display.js';

test('all seven tetrominoes spawn centered, in bounds, with distinct colors', () => {
  const types = Object.keys(TETROMINOES);
  assert.deepEqual(types.toSorted?.() ?? [...types].sort(), ['I', 'J', 'L', 'O', 'S', 'T', 'Z']);
  assert.equal(new Set(Object.values(TETROMINOES).map(shape => shape.color)).size, 7);
  types.forEach((type, index) => {
    const piece = spawnPiece(() => (index + 0.5) / 7);
    assert.equal(piece.type, type);
    assert.equal(piece.y, 0);
    assert.equal(piece.cells.length, 4);
    assert.equal(new Set(piece.cells.map(cell => cell.join(','))).size, 4);
    for (const [x, y] of piece.cells) {
      assert.ok(piece.x + x >= 0 && piece.x + x < 10);
      assert.ok(piece.y + y >= 0 && piece.y + y < 20);
    }
    const width = Math.max(...piece.cells.map(([x]) => x)) + 1;
    assert.equal(piece.x, Math.floor((10 - width) / 2));
    const screen = renderBoard(piece);
    assert.equal((screen.match(/██/g) ?? []).length, 4);
    assert.ok(screen.includes(`${TETROMINOES[type].color}██`));
    assert.ok(`${screen}\n`.split('\n').length <= 24);
    const rows = screen.replace(/\x1b\[[0-9;]*m/g, '').split('\n');
    for (const [x, y] of piece.cells) {
      assert.equal(rows[y + 2].slice(1 + (piece.x + x) * 2, 3 + (piece.x + x) * 2), '██');
    }
    piece.cells[0][0] = 99;
    assert.notEqual(TETROMINOES[type].cells[0][0], 99);
  });
});
