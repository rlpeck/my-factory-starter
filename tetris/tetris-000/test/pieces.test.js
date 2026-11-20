import test from 'node:test';
import assert from 'node:assert/strict';
import { createPiece, TETROMINOES } from '../src/pieces.js';
import { BOARD_WIDTH, BOARD_HEIGHT, renderDisplay } from '../src/display.js';

test('random generation selects all seven distinct four-cell shapes', () => {
  const types = ['I', 'O', 'T', 'S', 'Z', 'J', 'L'];
  assert.deepEqual(Object.keys(TETROMINOES), types);
  types.forEach((type, i) => {
    const piece = createPiece(() => (i + 0.5) / types.length);
    assert.equal(piece.type, type);
    assert.equal(piece.cells.length, 4);
    assert.equal(new Set(piece.cells.map(cell => cell.join(','))).size, 4);
    assert.equal(piece.y, 0);
    for (const [x, y] of piece.cells) {
      assert.ok(x + piece.x >= 0 && x + piece.x < BOARD_WIDTH);
      assert.ok(y + piece.y >= 0 && y + piece.y < BOARD_HEIGHT);
    }
    const rows = renderDisplay({ activePiece: piece }).split('\n');
    assert.equal(rows.length, 24);
    assert.equal((rows.join('\n').match(/\[\]/g) ?? []).length, 4);
    for (const [x, y] of piece.cells) {
      assert.equal(rows[2 + piece.y + y].slice(1 + (piece.x + x) * 2, 3 + (piece.x + x) * 2), '[]');
    }
  });
});

test('new pieces own their cells independently', () => {
  const piece = createPiece(() => 0);
  piece.cells[0][0] = 99;
  assert.equal(createPiece(() => 0).cells[0][0], 0);
});

test('rendering respects the active piece position', () => {
  const piece = { ...createPiece(() => 0), x: 2, y: 5 };
  const rows = renderDisplay({ activePiece: piece }).split('\n');
  assert.equal(rows[7], '|    [][][][]        |');
  assert.equal(rows[2], '|' + ' '.repeat(20) + '|');
});
