'use strict';

const assert = require('node:assert/strict');
const { EventEmitter } = require('node:events');
const { test } = require('node:test');
const { createTerminalController, FRAME_ROWS, MIN_COLUMNS } = require('../src/terminal.cjs');

function setup(isRaw = false) {
  const writes = [], rawModes = [], games = [], exits = [];
  let time = 0, interval, pauses = 0;
  const stdin = Object.assign(new EventEmitter(), {
    isRaw,
    setRawMode(value) { this.isRaw = value; rawModes.push(value); },
    pause() { pauses++; },
  });
  const stdout = Object.assign(new EventEmitter(), {
    columns: MIN_COLUMNS,
    rows: FRAME_ROWS,
    write(chunk) { writes.push(chunk); },
  });
  const token = Symbol('interval');
  const controller = createTerminalController({
    stdin, stdout, now: () => time,
    schedule(callback, delay) {
      assert.equal(delay, 50);
      interval = callback;
      return token;
    },
    cancel(handle) {
      assert.equal(handle, token);
      assert.ok(interval);
      interval = undefined;
    },
    createGame() {
      const calls = [];
      const game = { board: [], active: null, score: 0, gameOver: false, calls };
      for (const name of ['moveLeft', 'moveRight', 'rotate', 'softDrop', 'hardDrop', 'advance']) {
        game[name] = (...args) => calls.push([name, ...args]);
      }
      games.push(game);
      return game;
    },
    onQuit: code => exits.push(code),
  });
  controller.start();
  return {
    ...controller, stdin, stdout, writes, rawModes, games, exits,
    get scheduled() { return interval !== undefined; },
    get pauses() { return pauses; },
    key(name, modifiers) { stdin.emit('keypress', undefined, { name, ...modifiers }); },
    clock(value) { time = value; },
    tick() { interval(); },
    resize(columns, rows) { Object.assign(stdout, { columns, rows }); stdout.emit('resize'); },
  };
}

test('controller dispatches gameplay keys and ignores modified or unmapped input', () => {
  const terminal = setup();
  for (const key of ['left', 'right', 'up', 'down', 'space', 'x', 'r']) terminal.key(key);
  terminal.key('left', { ctrl: true });
  terminal.key('space', { meta: true });
  assert.equal(terminal.games.length, 1);
  assert.deepEqual(terminal.games[0].calls, [
    ['moveLeft'], ['moveRight'], ['rotate'], ['softDrop'], ['hardDrop'],
  ]);
});

test('restart replaces a finished game, redraws, and resets the gravity clock', () => {
  const terminal = setup();
  const [finished] = terminal.games;
  finished.gameOver = true;
  finished.score = 200;
  terminal.clock(50);
  terminal.tick();
  assert.match(terminal.writes.at(-1), /Score: 200  Game over/);
  terminal.key('space');
  assert.deepEqual(finished.calls, [['advance', 50]]);
  terminal.clock(80);
  terminal.key('r');
  assert.equal(terminal.games.length, 2);
  assert.match(terminal.writes.at(-1), /Score: 0/);
  assert.doesNotMatch(terminal.writes.at(-1), /Game over/);
  terminal.clock(100);
  terminal.tick();
  assert.deepEqual(terminal.games[1].calls, [['advance', 20]]);
});

test('undersized terminal pauses gravity and input without catching up on resize', () => {
  const terminal = setup();
  terminal.clock(50);
  terminal.tick();
  terminal.clock(60);
  terminal.resize(MIN_COLUMNS, FRAME_ROWS - 1);
  assert.match(terminal.writes.at(-1), /Resize/);
  terminal.key('down');
  terminal.clock(5000);
  terminal.tick();
  terminal.clock(8000);
  terminal.resize(MIN_COLUMNS, FRAME_ROWS);
  assert.match(terminal.writes.at(-1), /Score: 0/);
  terminal.clock(8050);
  terminal.tick();
  assert.deepEqual(terminal.games[0].calls, [['advance', 50], ['advance', 50]]);
});

test('quit restores raw mode and screen, cancels the timer, and detaches listeners once', () => {
  for (const [initialRaw, quit, code] of [
    [false, terminal => terminal.key('q'), 0],
    [true, terminal => terminal.key('c', { ctrl: true }), 130],
    [false, terminal => terminal.stdin.emit('end'), 0],
    [false, terminal => terminal.quit(143), 143],
  ]) {
    const terminal = setup(initialRaw);
    assert.equal(terminal.stdin.isRaw, true);
    assert.equal(terminal.writes[0], '\x1b[?1049h\x1b[?25l');
    terminal.resize(MIN_COLUMNS - 1, FRAME_ROWS);
    quit(terminal);
    terminal.stop();
    terminal.quit();
    assert.deepEqual(terminal.exits, [code]);
    assert.deepEqual(terminal.rawModes, [true, initialRaw]);
    assert.equal(terminal.stdin.isRaw, initialRaw);
    assert.equal(terminal.pauses, 1);
    assert.equal(terminal.scheduled, false);
    assert.equal(terminal.stdin.listenerCount('keypress'), 0);
    assert.equal(terminal.stdin.listenerCount('end'), 0);
    assert.equal(terminal.stdout.listenerCount('resize'), 0);
    assert.equal(terminal.writes.at(-1), '\x1b[0m\x1b[?1049l\x1b[?25h');
  }
});
