'use strict';

const assert = require('node:assert/strict');
const { test } = require('node:test');
const { Game } = require('../src/game.cjs');
const { frameRows, renderFrame, FRAME_ROWS, MIN_COLUMNS } = require('../src/terminal.cjs');

const stripAnsi = line => line.replace(/\x1b\[[0-9;]*[A-Za-z]/g, '');
const visibleRows = frame => stripAnsi(frame).split('\r\n');

test('a playable frame occupies exactly 24 rows with no wrap at the minimum width', () => {
  const game = new Game();
  const rows = visibleRows(renderFrame(game, MIN_COLUMNS, 24));
  assert.equal(FRAME_ROWS, 24);
  assert.equal(rows.length, 24);
  assert.ok(rows.every(row => row.length < MIN_COLUMNS));
  assert.equal(rows[0], `┌${'─'.repeat(20)}┐`);
  assert.ok(rows.slice(1, 21).every(row => /^│.{20}│$/u.test(row)));
  assert.equal(rows[21], `└${'─'.repeat(20)}┘`);
  assert.equal(rows[22], 'Score: 0');
  assert.match(rows[23], /←\/→ Move.*↑ Turn.*↓ Soft.*Space Drop.*Q Quit/);
});

test('blocks are Unicode with distinct colors and the active piece is overlaid without mutating the board', () => {
  const game = new Game();
  game.board[19].splice(0, 7, ...'IOTSZJL');
  const rows = frameRows(game);
  const colors = [...rows[20].matchAll(/\x1b\[(\d+)m██\x1b\[0m/g)].map(match => match[1]);
  assert.equal(colors.length, 7);
  assert.equal(new Set(colors).size, 7);
  assert.equal(rows.slice(1, 4).join('').match(/██/g).length, 4);
  assert.ok(game.board.slice(0, 3).flat().every(cell => cell === null));
});

test('game-over and restart prompts replace rows instead of appending to the frame', () => {
  const game = new Game();
  game.active = null;
  game.gameOver = true;
  game.score = 123;
  const rows = visibleRows(renderFrame(game, MIN_COLUMNS, FRAME_ROWS));
  assert.equal(rows.length, 24);
  assert.ok(rows.every(row => row.length < MIN_COLUMNS));
  assert.equal(rows[22], 'Score: 123  Game over');
  assert.equal(rows[23], 'R Restart  Q Quit');
});

test('undersized terminals receive one clipped resize notice instead of a board', () => {
  const game = new Game();
  for (const [columns, height] of [[MIN_COLUMNS - 1, 24], [MIN_COLUMNS, 23], [5, 1], [1, 1]]) {
    const rows = visibleRows(renderFrame(game, columns, height));
    assert.equal(rows.length, 1);
    assert.ok(rows[0].length < columns);
    assert.ok('Resize'.startsWith(rows[0]) || rows[0].startsWith('Resize'));
  }
});
