import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { BOARD_HEIGHT, BOARD_WIDTH, renderDisplay } from '../src/display.js';

test('empty board, score, borders and controls fit in 24 rows', () => {
  const rows = renderDisplay().split('\n');
  assert.equal(rows.length, 24);
  assert.equal(rows[0], 'TETRIS | Score: 0 | Level: 1');
  assert.equal(rows[1], '+' + '-'.repeat(BOARD_WIDTH * 2) + '+');
  assert.deepEqual(rows.slice(2, 2 + BOARD_HEIGHT),
    Array(BOARD_HEIGHT).fill('|' + ' '.repeat(BOARD_WIDTH * 2) + '|'));
  assert.equal(rows[22], rows[1]);
  assert.match(rows[23], /Quit: Q \/ Ctrl\+C/);
});

test('score can be rendered', () => {
  assert.match(renderDisplay({ score: 100 }), /^TETRIS \| Score: 100 \| Level: 1\n/);
});

test('entry point prints a plain snapshot when redirected', () => {
  const output = execFileSync(process.execPath, ['src/index.js'], { encoding: 'utf8' });
  assert.equal(output.trimEnd().split('\n').length, 24);
  assert.equal((output.match(/\[\]/g) ?? []).length, 4);
  assert.match(output, /^TETRIS \| Score: 0 \| Level: 1\n/);
  assert.ok(!output.includes('\x1b'));
});
