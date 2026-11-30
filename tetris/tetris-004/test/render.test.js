'use strict';

const assert = require('node:assert/strict');
const test = require('node:test');
const { Tetris } = require('../engine');
const { render, SCREEN_COLUMNS } = require('../render');

function checkFrame(frame, status) {
  const rows = frame.replace(/\x1b\[\d+m/g, '').split('\n');
  assert.equal(rows.length, 24, 'the controls must fit without a trailing newline');
  assert.equal(rows[0], `╭${'─'.repeat(20)}╮`);
  for (const row of rows.slice(1, 21)) assert.match(row, /^│(?:██|  ){10}│$/u);
  assert.equal(rows[21], `╰${'─'.repeat(20)}╯`);
  assert.equal(rows[22], status);
  assert.match(rows[23], /← → Move.*↑ Rotate.*↓ Soft drop.*Space Hard drop.*Q Quit/u);
  for (const row of rows) assert.ok(row.length <= SCREEN_COLUMNS);
  assert.match(frame, /^\x1b\[36m╭─+╮\x1b\[0m/u);
  assert.match(frame, /\x1b\[9[1-6]m██\x1b\[0m/u);
  return rows;
}

test('active frame shows colored Unicode borders and pieces in 24 rows', () => {
  const game = new Tetris({ random: () => 0 });
  game.board[19][0] = 'O';
  const frame = render(game);
  const rows = checkFrame(frame, 'Score: 0   Lines: 0');
  for (const { x, y } of game.activeCells()) {
    assert.equal(rows[y + 1].slice(1 + x * 2, 3 + x * 2), '██');
    assert.equal(game.board[y][x], null, 'rendering does not lock the active piece');
  }
  assert.match(frame.split('\n')[20], /^\x1b\[36m│\x1b\[0m\x1b\[93m██\x1b\[0m/u);
});

test('game-over frame keeps the message and controls within 24 rows', () => {
  const game = new Tetris({ random: () => 0 });
  for (let i = 0; i < 20 && !game.gameOver; i++) game.hardDrop();
  assert.equal(game.gameOver, true);
  assert.ok(game.score > 0);
  checkFrame(render(game), `Score: ${game.score}   Lines: ${game.lines}   ╳ GAME OVER`);
});
