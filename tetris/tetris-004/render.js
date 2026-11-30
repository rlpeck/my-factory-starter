'use strict';

const { WIDTH } = require('./engine');

const SCREEN_ROWS = 24;
const HELP = '← → Move  ↑ Rotate  ↓ Soft drop  Space Hard drop  Q Quit';
const SCREEN_COLUMNS = Math.max(WIDTH * 2 + 2, HELP.length);
const COLORS = { I: 96, J: 94, L: 33, O: 93, S: 92, T: 95, Z: 91 };
const RESET = '\x1b[0m';

function color(text, code) {
  return `\x1b[${code}m${text}${RESET}`;
}

function render(game) {
  const board = game.board.map(row => [...row]);
  for (const { x, y, type } of game.activeCells()) board[y][x] = type;

  const border = text => color(text, 36);
  const wall = border('│');
  const bar = '─'.repeat(WIDTH * 2);
  return [
    border(`╭${bar}╮`),
    ...board.map(row => wall + row.map(cell => cell ? color('██', COLORS[cell]) : '  ').join('') + wall),
    border(`╰${bar}╯`),
    `Score: ${game.score}   Lines: ${game.lines}${game.gameOver ? '   ╳ GAME OVER' : ''}`,
    HELP,
  ].join('\n');
}

module.exports = { render, SCREEN_ROWS, SCREEN_COLUMNS };
