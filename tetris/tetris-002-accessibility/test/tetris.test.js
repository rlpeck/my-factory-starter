import assert from 'node:assert/strict';
import test from 'node:test';
import stringWidth from 'string-width';
import { Game, HEIGHT, WIDTH, cells, sevenBag } from '../game.js';
import { MIN_COLS, MIN_ROWS, render } from '../render.js';

function gameWith(...types) {
  return new Game((function* () { while (true) yield* types; })());
}

test('each bag contains all seven tetrominoes', () => {
  const bag = sevenBag();
  for (let i = 0; i < 2; i++) {
    assert.deepEqual(Array.from({ length: 7 }, () => bag.next().value).sort(), ['I', 'J', 'L', 'O', 'S', 'T', 'Z']);
  }
});

test('gravity, rotation, movement, wall and stack collision', () => {
  const game = gameWith('I');
  game.tick();
  assert.equal(game.active.y, 1);
  assert.equal(game.score, 0);
  assert.equal(game.rotate(), true);
  assert.equal(new Set(cells(game.active).map(([x]) => x)).size, 1);
  while (game.move(-1)) {}
  assert.equal(cells(game.active)[0][0], 0);
  assert.equal(game.move(-1), false);
  assert.equal(game.rotate(), true, 'rotation kicks the piece away from the wall');

  game.board[5][0] = { id: 99, type: 'Z' };
  while (game.move(0, 1)) {}
  assert.ok(cells(game.active).every(([, y]) => y === 4));
  game.tick();
  assert.equal(game.board[4].filter(Boolean).length, 4);
  assert.equal(game.board[5][0].id, 99);
  assert.equal(game.active.y, 0);
});

test('soft drop, hard drop, multi-line clearing and scoring', () => {
  const game = gameWith('O', 'T');
  for (const y of [HEIGHT - 2, HEIGHT - 1]) {
    for (let x = 0; x < WIDTH; x++) {
      if (x !== 4 && x !== 5) game.board[y][x] = { id: 99, type: 'I' };
    }
  }
  const survivor = { id: 98, type: 'J' };
  game.board[HEIGHT - 3][0] = survivor;
  game.softDrop();
  assert.equal(game.active.y, 1);
  assert.equal(game.score, 1);
  game.hardDrop();
  assert.equal(game.score, 1 + 2 * 17 + 300);
  assert.equal(game.board[HEIGHT - 1][0], survivor);
  assert.equal(game.board.flat().filter(Boolean).length, 1);
  assert.equal(game.active.type, 'T');
});

test('blocked spawn ends the game and further inputs do not change it', () => {
  const game = gameWith('O');
  for (let i = 0; i < HEIGHT / 2; i++) game.hardDrop();
  assert.equal(game.gameOver, true);
  assert.equal(game.active, null);
  const score = game.score;
  game.tick();
  game.softDrop();
  game.hardDrop();
  assert.equal(game.score, score);
  assert.equal(game.move(1), false);
  assert.equal(game.rotate(), false);
});

test('monochrome cues distinguish empty, falling and touching same-type locked pieces', () => {
  const game = gameWith('O');
  game.hardDrop();
  for (let i = 0; i < 2; i++) game.move(1);
  game.hardDrop();
  while (game.move(0, 1)) {}
  const lines = render(game, { color: false }).split('\n');
  const row = y => lines[y + 2];
  assert.ok(lines[0].includes('M: Color'));
  assert.ok(!lines.join('').includes('\x1b'));
  assert.ok(row(HEIGHT - 3).includes(' · '));
  assert.ok(row(HEIGHT - 3).includes(' └──┘ '));
  assert.ok(row(HEIGHT - 2).includes(' ┏━━┓  ┏━━┓ '));
  game.tick();
  const locked = render(game, { color: false }).split('\n');
  assert.ok(locked[HEIGHT - 3 + 2].includes(' ┗━━┛ '));
  assert.ok(locked[HEIGHT - 2 + 2].includes(' ┏━━┓ '), 'vertical contact leaves strokes disconnected');
});

test('frames fit at the minimum size in both modes, including game over', () => {
  const game = gameWith('O');
  const frame = color => render(game, { color, rows: MIN_ROWS, cols: MIN_COLS });
  const check = () => {
    assert.match(frame(true), /\x1b\[\d+m/);
    for (const color of [true, false]) {
      const lines = frame(color).split('\n');
      // Match the README's single-column East Asian Ambiguous requirement.
      // string-width ignores color escapes when measuring display columns.
      const widths = lines.map(line => stringWidth(line, { ambiguousIsNarrow: true }));
      assert.equal(lines.length, 24);
      for (const [index, width] of widths.entries()) {
        assert.ok(width < MIN_COLS, `row ${index + 1} uses ${width} display columns`);
      }
      assert.ok(widths.slice(1, -1).every(width => width === WIDTH * 3 + 2),
        'board rows and borders have the same display width');
      assert.match(lines[0], /^Score: \d+.*Q: Quit/);
      assert.match(lines.at(-1), game.gameOver ? /Game over/ : /Move.*Rotate.*Soft drop.*Hard drop/);
    }
  };
  check();
  while (!game.gameOver) game.hardDrop();
  check();
});

test('undersized terminals get a single compact resize prompt', () => {
  const game = gameWith('I');
  assert.match(render(game, { cols: MIN_COLS, rows: MIN_ROWS - 1 }), /^Resize to 48x24[^\n]*$/);
  assert.match(render(game, { cols: MIN_COLS - 1, rows: MIN_ROWS }), /^Resize to 48x24[^\n]*$/);
  assert.equal(render(game, { cols: 8, rows: 1 }), 'Resize ');
});
