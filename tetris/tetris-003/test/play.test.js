const assert = require('node:assert/strict');
const { test } = require('node:test');
const { Game, HEIGHT } = require('../src/game');

test('each bag spawns all seven tetrominoes', () => {
  const game = new Game(() => 0.25);
  for (let bag = 0; bag < 2; bag++) {
    const types = [];
    for (let piece = 0; piece < 7; piece++) {
      types.push(game.active.type);
      game.spawn();
    }
    assert.equal(types.sort().join(''), 'IJLOSTZ');
  }
});

test('gravity places a whole piece on the floor and spawns another', () => {
  const game = new Game(() => 0.99);
  const first = game.active;
  for (let tick = 0; tick < HEIGHT && game.active.type === first.type; tick++) {
    game.step();
  }
  assert.notEqual(game.active.type, first.type);
  assert.equal(game.board.flat().filter(Boolean).length, 4);
  assert.ok(game.board[HEIGHT - 1].includes(first.type));
});
