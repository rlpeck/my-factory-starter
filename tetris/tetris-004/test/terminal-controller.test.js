'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { EventEmitter } = require('node:events');
const { HEIGHT, WIDTH } = require('../engine');
const { startController } = require('../terminal');

function setup({ raw = false, gameOverOn } = {}) {
  const calls = [];
  const output = [];
  const exitCodes = [];
  const timers = new Map();
  const cancelled = [];
  const stdin = Object.assign(new EventEmitter(), {
    isRaw: raw,
    paused: true,
    setRawMode(value) { this.isRaw = value; },
    pause() { this.paused = true; },
    resume() { this.paused = false; },
  });
  const stdout = Object.assign(new EventEmitter(), {
    rows: 24, columns: 80,
    write(text) { output.push(text); },
  });
  const game = {
    board: Array.from({ length: HEIGHT }, () => Array(WIDTH).fill(null)),
    activeCells: () => [],
    score: 0,
    lines: 0,
    gameOver: false,
  };
  for (const method of ['move', 'rotate', 'softDrop', 'hardDrop', 'tick']) {
    game[method] = (...args) => {
      calls.push([method, ...args]);
      if (method === gameOverOn) game.gameOver = true;
    };
  }
  const scheduler = {
    setInterval(callback, delay) {
      timers.set(0, { callback, delay });
      return 0;
    },
    clearInterval(handle) {
      cancelled.push(handle);
      timers.delete(handle);
    },
  };
  const stop = startController({ game, stdin, stdout, scheduler, onQuit: code => exitCodes.push(code) });
  const press = (name, modifiers) => stdin.emit('keypress', '', { name, ...modifiers });
  return { calls, output, exitCodes, timers, cancelled, stdin, stdout, stop, press };
}

test('controller dispatches keypresses and gravity, and redraws after each game action', () => {
  const { calls, output, timers, stop, press } = setup();
  assert.equal(timers.get(0).delay, 500);
  const initialOutputCount = output.length;
  for (const key of ['left', 'right', 'up', 'down', 'space', 'escape']) press(key);
  timers.get(0).callback();
  assert.deepEqual(calls, [['move', -1], ['move', 1], ['rotate'], ['softDrop'], ['hardDrop'], ['tick']]);
  assert.equal(output.length - initialOutputCount, calls.length);
  stop();
});

for (const gameOverOn of ['tick', 'hardDrop']) {
  test(`game over from ${gameOverOn} cancels gravity but still accepts quit`, () => {
    const { calls, output, exitCodes, timers, cancelled, press } = setup({ gameOverOn });
    if (gameOverOn === 'tick') timers.get(0).callback();
    else press('space');
    assert.match(output.at(-1), /GAME OVER/);
    assert.equal(timers.size, 0);
    assert.deepEqual(cancelled, [0]);
    press('left');
    assert.deepEqual(calls, [[gameOverOn]]);
    press('q');
    assert.deepEqual(exitCodes, [0]);
    assert.deepEqual(cancelled, [0]);
  });
}

test('quit and external stop cancel gravity and restore the terminal once', () => {
  for (const [quit, raw, expectedCodes] of [
    [terminal => terminal.press('q'), false, [0]],
    [terminal => terminal.press('c', { ctrl: true }), true, [130]],
    [terminal => terminal.stop(), false, []],
  ]) {
    const terminal = setup({ raw });
    const { output, exitCodes, timers, cancelled, stdin, stdout, stop, press } = terminal;
    assert.equal(stdin.isRaw, true);
    assert.equal(stdin.paused, false);
    assert.equal(output[0], '\x1b[?1049h\x1b[?25l\x1b[2J');
    quit(terminal);
    assert.equal(stdin.isRaw, raw);
    assert.equal(stdin.paused, true);
    assert.equal(stdin.listenerCount('keypress'), 0);
    assert.equal(stdout.listenerCount('resize'), 0);
    assert.equal(timers.size, 0);
    assert.equal(output.at(-1), '\x1b[0m\x1b[?25h\x1b[?1049l');
    const finalOutputCount = output.length;
    stop();
    press('q');
    stdout.emit('resize');
    assert.equal(output.length, finalOutputCount);
    assert.deepEqual(cancelled, [0]);
    assert.deepEqual(exitCodes, expectedCodes);
  }
});
