'use strict';

const readline = require('node:readline');
const { Tetris } = require('./engine');
const { render, SCREEN_ROWS, SCREEN_COLUMNS } = require('./render');

function keyAction(key = {}) {
  if (key.ctrl && key.name === 'c') return 'quit';
  if (key.ctrl || key.meta) return undefined;
  return {
    left: 'left', right: 'right', up: 'rotate', down: 'softDrop',
    space: 'hardDrop', q: 'quit',
  }[key.name];
}

// The input stream emits readline-style keypress events. Returns an idempotent stop function.
function startController({ game, stdin, stdout, scheduler, onQuit = () => {} }) {
  const wasRaw = stdin.isRaw;
  let gravity;
  let stopped = false;

  function cancelGravity() {
    if (gravity === undefined) return;
    scheduler.clearInterval(gravity);
    gravity = undefined;
  }

  function draw() {
    const frame = stdout.rows < SCREEN_ROWS || stdout.columns < SCREEN_COLUMNS
      ? `Resize to ${SCREEN_COLUMNS}x${SCREEN_ROWS} or press Q`.slice(0, stdout.columns)
      : render(game);
    // No trailing newline: the last line can occupy the terminal's bottom row.
    stdout.write(`\x1b[H${frame.split('\n').join('\x1b[K\r\n')}\x1b[K`);
    if (game.gameOver) cancelGravity();
  }

  function resize() {
    stdout.write('\x1b[2J');
    draw();
  }

  function stop() {
    if (stopped) return;
    stopped = true;
    cancelGravity();
    stdin.removeListener('keypress', onKey);
    stdin.pause();
    stdout.removeListener('resize', resize);
    stdin.setRawMode(wasRaw);
    stdout.write('\x1b[0m\x1b[?25h\x1b[?1049l');
  }

  function onKey(_text, key) {
    const action = keyAction(key);
    if (action === 'quit') {
      stop();
      onQuit(key.ctrl ? 130 : 0);
      return;
    }
    if (game.gameOver) return;
    switch (action) {
      case 'left': game.move(-1); break;
      case 'right': game.move(1); break;
      case 'rotate': game.rotate(); break;
      case 'softDrop': game.softDrop(); break;
      case 'hardDrop': game.hardDrop(); break;
      default: return;
    }
    draw();
  }

  stdin.setRawMode(true);
  stdin.on('keypress', onKey);
  stdout.on('resize', resize);
  stdout.write('\x1b[?1049h\x1b[?25l\x1b[2J');
  draw();
  if (!game.gameOver) {
    gravity = scheduler.setInterval(() => {
      game.tick();
      draw();
    }, 500);
  }
  stdin.resume();
  return stop;
}

function run() {
  const { stdin, stdout } = process;
  if (!stdin.isTTY || !stdout.isTTY) {
    console.error('Tetris needs an interactive terminal.');
    process.exitCode = 1;
    return;
  }

  const signals = { SIGHUP: 129, SIGINT: 130, SIGTERM: 143 };
  const onSignal = {};
  readline.emitKeypressEvents(stdin);
  const stop = startController({
    game: new Tetris(), stdin, stdout, scheduler: { setInterval, clearInterval }, onQuit: exit,
  });
  process.once('exit', stop);
  for (const [signal, code] of Object.entries(signals)) {
    onSignal[signal] = () => exit(code);
    process.on(signal, onSignal[signal]);
  }

  function exit(code) {
    process.removeListener('exit', stop);
    for (const signal of Object.keys(signals)) process.removeListener(signal, onSignal[signal]);
    stop();
    process.exitCode = code;
  }
}

if (require.main === module) run();
module.exports = { keyAction, startController };
