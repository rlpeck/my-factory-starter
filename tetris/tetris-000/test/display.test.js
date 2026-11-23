import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { renderWelcome } from '../src/display.js';

test('welcome is colorful Unicode and fits within 24 rows', () => {
  const screen = renderWelcome();
  assert.ok(screen.split('\n').length <= 24);
  assert.match(screen, /\x1b\[96m/);
  assert.match(screen, /╔/);
  assert.match(screen, /T E T R I S/);
  assert.match(screen, /Ctrl\+C/);
});

test('program prints the welcome and exits when input is not a terminal', () => {
  const result = spawnSync(process.execPath, ['src/index.js'], {
    cwd: new URL('..', import.meta.url),
    encoding: 'utf8',
    timeout: 3000,
  });
  assert.equal(result.error, undefined);
  assert.equal(result.status, 0);
  assert.equal(result.stderr, '');
  assert.equal(result.stdout, `${renderWelcome()}\n`);
});
