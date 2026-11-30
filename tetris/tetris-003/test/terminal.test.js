const assert = require('node:assert/strict');
const { EventEmitter } = require('node:events');
const { PassThrough, Writable } = require('node:stream');
const { test } = require('node:test');
const { startSession } = require('../src/terminal');

const ENTER = '\x1b[?1049h\x1b[?25l';
const RESTORE = '\x1b[?25h\x1b[?1049l';

function inputListeners(input) {
  return new Map(input.eventNames().map(event => [event, input.rawListeners(event)]));
}

function setup({ raw = false, flowing = false, configureInput = () => {} } = {}) {
  const input = new PassThrough();
  input.isRaw = raw;
  input.setRawMode = value => { input.isRaw = value; };
  if (flowing) input.resume();
  configureInput(input);
  const originalListeners = inputListeners(input);
  let screen = '';
  const output = new Writable({
    write(chunk, _, done) { screen += chunk; done(); },
  });
  const signals = new EventEmitter();
  const jobs = new Map();
  const scheduler = {
    setInterval(callback, ms) {
      assert.equal(ms, 500);
      jobs.set(0, callback);
      return 0;
    },
    clearInterval(id) { assert.ok(jobs.delete(id)); },
  };
  const actions = [];
  const game = {
    score: 0,
    gameOver: false,
    displayBoard: () => [],
    move: dx => actions.push(dx),
    rotate: () => actions.push('rotate'),
    step: () => actions.push('step'),
    hardDrop: () => actions.push('drop'),
  };
  const codes = [];
  const session = startSession({ input, output, scheduler, signals, game, onQuit: code => codes.push(code) });
  assert.equal(input.isRaw, true);
  assert.equal(input.readableFlowing, true);
  assert.ok(screen.startsWith(ENTER));
  return { input, originalListeners, signals, jobs, actions, codes, game, session, screen: () => screen };
}

function assertRestored(ctx, { raw = false, flowing = false, codes = [] } = {}) {
  assert.equal(ctx.input.isRaw, raw);
  assert.equal(ctx.input.readableFlowing, flowing);
  assert.deepEqual(inputListeners(ctx.input), ctx.originalListeners);
  assert.deepEqual(ctx.signals.eventNames(), []);
  assert.equal(ctx.jobs.size, 0);
  assert.deepEqual(ctx.codes, codes);
  assert.ok(ctx.screen().endsWith(RESTORE));
  assert.equal(ctx.screen().split(RESTORE).length, 2);
}

test('dispatches terminal bytes and scheduled gravity, then restores on quit', () => {
  const ctx = setup();
  ctx.input.write('\x1b[');
  ctx.input.write('D\x1b[C\x1b[A\x1b[B x');
  ctx.jobs.get(0)();
  assert.deepEqual(ctx.actions, [-1, 1, 'rotate', 'step', 'drop', 'step']);
  ctx.input.write('q');
  ctx.session.stop();
  assertRestored(ctx, { codes: [0] });
});

for (const [signal, code] of [['SIGINT', 130], ['SIGTERM', 143], ['SIGHUP', 129], ['exit', undefined]]) {
  test(`restores an already-raw flowing input on ${signal}`, () => {
    const ctx = setup({ raw: true, flowing: true });
    ctx.signals.emit(signal);
    assertRestored(ctx, { raw: true, flowing: true, codes: code === undefined ? [] : [code] });
  });
}

test('teardown preserves caller-owned input listeners and stops decoding', () => {
  const received = [];
  const ctx = setup({
    flowing: true,
    configureInput(input) {
      input.on('data', chunk => received.push(chunk.toString()));
      input.on('keypress', key => received.push(key));
      input.on('newListener', () => {});
    },
  });
  ctx.input.write('q');
  assertRestored(ctx, { flowing: true, codes: [0] });

  ctx.input.write('\x1b[D');
  ctx.input.emit('keypress', 'caller event');
  assert.deepEqual(received, ['q', '\x1b[D', 'caller event']);
  assert.deepEqual(ctx.actions, []);
  assertRestored(ctx, { flowing: true, codes: [0] });
});

test('game over stops gravity but Ctrl+C still restores the terminal', () => {
  const ctx = setup();
  ctx.game.hardDrop = () => { ctx.game.gameOver = true; };
  ctx.input.write(' \x1b[D');
  assert.equal(ctx.jobs.size, 0);
  assert.deepEqual(ctx.actions, []);
  assert.match(ctx.screen(), /Game over!/);
  ctx.input.write('\x03');
  assertRestored(ctx, { codes: [130] });
});
