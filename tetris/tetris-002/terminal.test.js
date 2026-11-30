const assert = require('node:assert/strict');
const {spawnSync} = require('node:child_process');
const {EventEmitter} = require('node:events');
const test = require('node:test');
const {stripVTControlCharacters} = require('node:util');
const {Game} = require('./game');
const {frame, startSession} = require('./terminal');

test('importing the renderer without a TTY does not start the CLI', () => {
  const result = spawnSync(process.execPath, ['-e', 'require(process.argv[1])', require.resolve('./terminal')],
    {encoding: 'utf8', timeout: 3000});
  assert.ifError(result.error);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, '');
  assert.equal(result.stderr, '');
});

function assertFits(lines, {columns, rows}) {
  assert.ok(lines.length <= Math.min(rows, 24));
  for (const line of lines) {
    const visible = stripVTControlCharacters(line);
    assert.doesNotMatch(visible, /[\r\n\t]/);
    // The renderer uses only single-column glyphs; ANSI colors take no columns.
    assert.ok([...visible].length < columns, `line would reach the wrap column: ${visible}`);
  }
}

for (const columns of [80, 23, 22]) {
  for (const over of [false, true]) {
    test(`${columns} columns: ${over ? 'game over' : 'play'} fits in 24 rows`, () => {
      const game = new Game({nextPiece: () => 'O'});
      if (over) {
        for (let i = 0; !game.over && i < 25; i++) game.hardDrop();
        assert.equal(game.over, true);
      }
      const dimensions = {columns, rows: 24};
      const lines = frame(game, dimensions);
      assertFits(lines, dimensions);
      if (columns === 22) {
        assert.equal(lines.length, 1);
        assert.match(lines[0], over ? /^Game over/ : /^Resize/);
      } else {
        assert.equal(lines.length, 24);
        assert.equal(lines[0], `${over ? 'Game over · ' : ''}Score: ${game.score}`);
        assert.match(lines[1], /^┌─+┐$/);
        assert.match(lines[22], /^└─+┘$/);
        assert.match(lines[23], /Q/);
        assert.match(lines.join('\n'), /\x1b\[\d+m  \x1b\[0m/);
      }
    });
  }
}

test('short terminals show a resize message instead of a clipped board', () => {
  const dimensions = {columns: 80, rows: 23};
  const lines = frame(new Game(), dimensions);
  assertFits(lines, dimensions);
  assert.deepEqual(lines, ['Resize to 23×24 · Q quits']);
});

const enterScreen = '\x1b[?1049h\x1b[?25l';
const leaveScreen = '\x1b[0m\x1b[?25h\x1b[?1049l';
const redraw = '\x1b[H\x1b[J';

function fakeTerminal(isRaw = false) {
  const writes = [];
  const input = Object.assign(new EventEmitter(), {
    isRaw,
    paused: true,
    setRawMode(value) { this.isRaw = value; },
    resume() { this.paused = false; },
    pause() { this.paused = true; },
  });
  const output = Object.assign(new EventEmitter(), {
    columns: 80, rows: 24, write: text => writes.push(text),
  });
  return {input, output, writes};
}

function session({isRaw = false, game = new Game({nextPiece: () => 'O'})} = {}) {
  const {input, output, writes} = fakeTerminal(isRaw);
  let tick;
  let cancellations = 0;
  let stops = 0;
  const stop = startSession({input, output, game,
    schedule(callback, delay) {
      assert.equal(delay, 550);
      tick = callback;
      return 0;
    },
    cancel(id) {
      assert.equal(id, 0);
      cancellations++;
    },
    onStop() { stops++; },
  });
  return {input, output, writes, tick, stop, game,
    key: (name, ctrl = false) => input.emit('keypress', '', {name, ctrl}),
    cancellations: () => cancellations, stops: () => stops,
  };
}

for (const failure of ['scheduler', 'first redraw']) {
  test(`startup rolls back when the ${failure} throws`, () => {
    const {input, output, writes} = fakeTerminal();
    const error = new Error(`${failure} failed`);
    const game = new Game({nextPiece: () => 'O'});
    const before = game.active;
    let tick;
    const cancelled = [];
    const write = output.write;
    output.write = text => {
      if (text.startsWith(redraw)) throw error;
      write(text);
    };
    assert.throws(() => startSession({input, output, game,
      schedule(callback) {
        tick = callback;
        if (failure === 'scheduler') throw error;
        return 0;
      },
      cancel(id) { cancelled.push(id); },
    }), thrown => thrown === error);
    assert.equal(input.isRaw, false);
    assert.equal(input.paused, true);
    assert.equal(input.listenerCount('keypress'), 0);
    assert.equal(output.listenerCount('resize'), 0);
    assert.deepEqual(writes, [enterScreen, leaveScreen]);
    assert.deepEqual(cancelled, failure === 'scheduler' ? [] : [0]);
    tick();
    assert.deepEqual(game.active, before);
  });
}

test('startup preserves the first redraw error even when timer cancellation throws', () => {
  const {input, output, writes} = fakeTerminal();
  const redrawError = new Error('first redraw failed');
  const game = new Game({nextPiece: () => 'O'});
  const before = game.active;
  let tick;
  const cancelled = [];
  const write = output.write;
  output.write = text => {
    if (text.startsWith(redraw)) throw redrawError;
    write(text);
  };
  assert.throws(() => startSession({input, output, game,
    schedule(callback) { tick = callback; return 0; },
    cancel(id) { cancelled.push(id); throw new Error('cancel failed'); },
  }), error => error === redrawError);
  assert.deepEqual(cancelled, [0]);
  assert.equal(input.isRaw, false);
  assert.equal(input.paused, true);
  assert.equal(input.listenerCount('keypress'), 0);
  assert.equal(output.listenerCount('resize'), 0);
  assert.deepEqual(writes, [enterScreen, leaveScreen]);
  tick();
  assert.deepEqual(game.active, before);
});

test('quit attempts later cleanup even when cancellation and listener removal throw', () => {
  const {input, output, writes} = fakeTerminal();
  const cancelError = new Error('cancel failed');
  const listenerError = new Error('listener removal failed');
  const game = new Game({nextPiece: () => 'O'});
  const before = game.active;
  let stops = 0;
  input.off = () => { throw listenerError; };
  const stop = startSession({input, output, game,
    schedule: () => 0,
    cancel() { throw cancelError; },
    onStop() { stops++; },
  });
  assert.throws(() => input.emit('keypress', '', {name: 'q'}), error => {
    assert.ok(error instanceof AggregateError);
    assert.deepEqual(error.errors, [cancelError, listenerError]);
    return true;
  });
  assert.equal(output.listenerCount('resize'), 0);
  assert.equal(input.isRaw, false);
  assert.equal(input.paused, true);
  assert.equal(writes.at(-1), leaveScreen);
  input.emit('keypress', '', {name: 'left'});
  assert.deepEqual(game.active, before);
  stop();
  assert.equal(stops, 1);
});

test('session handles keypresses, gravity and resize without scrolling', () => {
  const s = session();
  assert.equal(s.input.isRaw, true);
  assert.equal(s.input.paused, false);
  assert.equal(s.writes[0], enterScreen);
  assert.equal(s.writes[1], redraw + frame(s.game, s.output).join('\r\n'));
  const initialFrame = s.writes[1];
  s.key('left');
  assert.notEqual(s.writes.at(-1), initialFrame);
  assert.equal(s.game.visibleBoard()[0][3], 'O');
  s.key('down');
  assert.equal(s.game.score, 1);
  s.tick();
  assert.equal(s.game.visibleBoard()[2][3], 'O');
  assert.equal(s.game.score, 1);
  assertFits(s.writes.at(-1).slice(redraw.length).split('\r\n'), s.output);

  s.output.columns = 22;
  s.output.emit('resize');
  assert.match(s.writes.at(-1).slice(redraw.length), /^Resize/);
  const count = s.writes.length;
  s.tick();
  s.key('space');
  assert.equal(s.writes.length, count);
  assert.equal(s.game.visibleBoard()[2][3], 'O');
  s.output.columns = 80;
  s.output.emit('resize');
  assert.equal(s.writes.at(-1), redraw + frame(s.game, s.output).join('\r\n'));
  s.key('q');
  assert.equal(s.input.isRaw, false);
  assert.equal(s.input.paused, true);
  assert.equal(s.writes.at(-1), leaveScreen);
  assert.equal(s.cancellations(), 1);
  assert.equal(s.stops(), 1);
  assert.equal(s.input.listenerCount('keypress'), 0);
  assert.equal(s.output.listenerCount('resize'), 0);
  s.tick();
  s.stop();
  assert.equal(s.writes.length, count + 2);
  assert.equal(s.stops(), 1);
});

test('game over stops gravity but still redraws on resize and accepts Ctrl-C', () => {
  const game = new Game({nextPiece: () => 'O'});
  const s = session({isRaw: true, game});
  for (let i = 0; !game.over && i < 20; i++) s.key('space');
  assert.equal(game.over, true);
  assert.equal(s.cancellations(), 1);
  assert.match(s.writes.at(-1).slice(redraw.length), /^Game over/);
  assertFits(s.writes.at(-1).slice(redraw.length).split('\r\n'), s.output);
  const count = s.writes.length;
  s.tick();
  s.key('left');
  assert.equal(s.writes.length, count);
  s.output.columns = 22;
  s.output.emit('resize');
  assert.match(s.writes.at(-1).slice(redraw.length), /^Game over/);
  assert.equal(s.writes.length, count + 1);
  s.key('c', true);
  assert.equal(s.writes.at(-1), leaveScreen);
  assert.equal(s.input.isRaw, true);
  assert.equal(s.cancellations(), 1);
});
