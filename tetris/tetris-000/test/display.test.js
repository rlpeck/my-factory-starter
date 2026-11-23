import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { renderDisplay } from '../src/display.js';
test('empty 10-by-20 board fits with score and controls in 24 rows', () => {
  const rows = renderDisplay().split('\n');
  assert.equal(rows.length, 24);
  assert.match(rows[0], /Score: 0/);
  assert.equal(rows[1], '+--------------------+');
  assert.deepEqual(rows.slice(2,22), Array(20).fill('|                    |'));
  assert.equal(rows[22], rows[1]);
  assert.match(rows[23], /Q.*Ctrl\+C/);
});
for (const input of ['q', 'Q', '\x03', '']) {
  test(`clean exit for ${JSON.stringify(input)}`, () => {
    const result = spawnSync(process.execPath, ['src/index.js'], { input, encoding: 'utf8', timeout: 2000 });
    assert.ifError(result.error);
    assert.equal(result.status, 0);
    assert.equal(result.stderr, '');
    assert.equal(result.stdout.trimEnd(), renderDisplay());
  });
}
