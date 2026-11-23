import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { renderBoard } from '../src/display.js';
import { createGame } from '../src/game.js';
import { TETROMINOES } from '../src/pieces.js';

const stripAnsi = text => text.replace(/\x1b\[[0-9;]*m/g, '');

test('board is colorful Unicode and fits within 24 terminal rows', () => {
  const screen = renderBoard();
  // Include the trailing newline printed by the entry point.
  assert.ok(`${screen}\n`.split('\n').length <= 24);
  assert.match(screen, /\x1b\[96m/);
  assert.match(screen, /╔/);
  assert.match(screen, /T E T R I S/);
  assert.match(screen, /Score: 0/);
  assert.match(screen, /Lines: 0/);
  assert.match(screen, /Q \/ Esc: quit/);
  assert.match(screen, /Ctrl\+C: quit/);
});

test('all piece previews and game states stay within the terminal budget', () => {
  for (const type of Object.keys(TETROMINOES)) {
    for (const status of ['playing', 'paused', 'stopped']) {
      const game = createGame(() => 0);
      game.nextPiece = { type, cells: TETROMINOES[type].cells };
      game.score = 123456;
      game.lines = 100;
      game.paused = status === 'paused';
      game.stopped = status === 'stopped';
      if (game.stopped) game.activePiece = null;
      const screen = renderBoard(game.activePiece, game.board, game);
      assert.equal(`${screen}\n`.split('\n').length, 24);
      for (const row of stripAnsi(screen).split('\n')) {
        assert.ok([...row].length <= 44, `row exceeds documented width: ${row}`);
      }
      assert.match(screen, /Score: 123456/);
      if (game.paused) assert.match(screen, /PAUSED/);
      if (game.stopped) assert.match(screen, /GAME OVER/);
    }
  }
});

test('empty board has exactly 20 rows of 10 two-column cells', () => {
  const lines = stripAnsi(renderBoard()).split('\n');
  assert.equal(lines[1], `╔${'═'.repeat(20)}╗`);
  const boardRows = lines.filter(line => line.startsWith('║'));
  assert.equal(boardRows.length, 20);
  for (const row of boardRows) {
    assert.equal(row.slice(0, 22), `║${'··'.repeat(10)}║`);
  }
  assert.equal(lines.at(-1), `╚${'═'.repeat(20)}╝`);
});

test('program prints the board and exits when input is not a terminal', () => {
  const result = spawnSync(process.execPath, ['src/index.js'], {
    cwd: new URL('..', import.meta.url),
    encoding: 'utf8',
    timeout: 3000,
  });
  assert.equal(result.error, undefined);
  assert.equal(result.status, 0);
  assert.equal(result.stderr, '');
  const rows = stripAnsi(result.stdout).split('\n');
  const board = rows.filter(row => row.startsWith('║')).map(row => row.slice(0, 22)).join('\n');
  assert.equal((board.match(/██/g) ?? []).length, 4);
  assert.equal((stripAnsi(result.stdout).match(/██/g) ?? []).length, 8);
  assert.ok(result.stdout.split('\n').length <= 24);
  assert.match(result.stdout, /Score: 0/);
});
