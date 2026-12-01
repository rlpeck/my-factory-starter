'use strict';

const { emitKeypressEvents } = require('node:readline');
const { performance } = require('node:perf_hooks');
const { Game, WIDTH, HEIGHT } = require('./game.cjs');

const ESC = '\x1b[';
const COLORS = { I: 96, O: 93, T: 95, S: 92, Z: 91, J: 94, L: 33 };
const CONTROLS = '←/→ Move  ↑ Turn  ↓ Soft  Space Drop  Q Quit';
const RESTART = 'R Restart  Q Quit';
const FRAME_ROWS = HEIGHT + 4;
// Leave one unused column so drawing never reaches the wrap margin.
const MIN_COLUMNS = Math.max(WIDTH * 2 + 2, CONTROLS.length) + 1;
const RESIZE = `Resize to ${MIN_COLUMNS}×${FRAME_ROWS} (Q quits)`;

function frameRows({ board, active, score, gameOver }) {
  const field = board.map(row => row.slice());
  if (active) {
    for (const [dx, dy] of active.cells) field[active.y + dy][active.x + dx] = active.type;
  }
  return [
    `┌${'─'.repeat(WIDTH * 2)}┐`,
    ...field.map(row => `│${row.map(cell => cell ? `${ESC}${COLORS[cell]}m██${ESC}0m` : '  ').join('')}│`),
    `└${'─'.repeat(WIDTH * 2)}┘`,
    `Score: ${score}${gameOver ? '  Game over' : ''}`,
    gameOver ? RESTART : CONTROLS,
  ];
}

function fitsTerminal(columns, rows) {
  return columns >= MIN_COLUMNS && rows >= FRAME_ROWS;
}

function renderFrame(game, columns, rows) {
  const lines = fitsTerminal(columns, rows)
    ? frameRows(game)
    : [RESIZE.slice(0, Math.max(0, columns - 1))];
  return `${ESC}H${lines.join(`${ESC}K\r\n`)}${ESC}J`;
}

const ACTIONS = new Map([
  ['left', 'moveLeft'], ['right', 'moveRight'], ['up', 'rotate'],
  ['down', 'softDrop'], ['space', 'hardDrop'],
]);

function createTerminalController({ stdin, stdout, now, schedule, cancel, createGame, onQuit }) {
  let game;
  let lastTick;
  let lastFrame;
  let timer;
  let running = false;
  let originalRawMode;
  const fits = () => fitsTerminal(stdout.columns, stdout.rows);

  function draw() {
    const frame = renderFrame(game, stdout.columns, stdout.rows);
    if (frame !== lastFrame) {
      stdout.write(frame);
      lastFrame = frame;
    }
  }

  function tick() {
    const time = now();
    if (fits()) game.advance(time - lastTick);
    lastTick = time;
    draw();
  }

  function resize() {
    lastTick = now();
    lastFrame = undefined;
    draw();
  }

  function stop() {
    if (!running) return;
    running = false;
    if (timer !== undefined) cancel(timer);
    timer = undefined;
    stdout.off('resize', resize);
    stdin.off('keypress', keypress);
    stdin.off('end', end);
    stdin.setRawMode(originalRawMode);
    stdin.pause();
    stdout.write(`${ESC}0m${ESC}?1049l${ESC}?25h`);
  }

  function quit(code = 0) {
    if (!running) return;
    stop();
    onQuit(code);
  }

  function end() {
    quit();
  }

  function keypress(_text, { name, ctrl, meta } = {}) {
    if (ctrl && name === 'c') return quit(130);
    if (ctrl || meta) return;
    if (name === 'q') return quit();
    if (!fits()) return;
    if (game.gameOver) {
      if (name !== 'r') return;
      game = createGame();
      lastTick = now();
    } else {
      const action = ACTIONS.get(name);
      if (!action) return;
      game[action]();
    }
    draw();
  }

  function start() {
    if (running) return;
    game = createGame();
    lastTick = now();
    lastFrame = undefined;
    originalRawMode = stdin.isRaw;
    running = true;
    stdin.setRawMode(true);
    stdin.on('keypress', keypress);
    stdin.on('end', end);
    stdout.on('resize', resize);
    stdout.write(`${ESC}?1049h${ESC}?25l`);
    draw();
    timer = schedule(tick, 50);
  }

  return { start, stop, quit };
}

function main() {
  const { stdin, stdout, stderr } = process;
  if (!stdin.isTTY || !stdout.isTTY) {
    stderr.write('Tetris requires an interactive terminal.\n');
    process.exitCode = 1;
    return;
  }

  const controller = createTerminalController({
    stdin, stdout,
    now: () => performance.now(),
    schedule: setInterval,
    cancel: clearInterval,
    createGame: () => new Game(),
    onQuit(code) {
      process.exitCode = code;
      process.off('exit', controller.stop);
      for (const [signal, handler] of signalHandlers) process.off(signal, handler);
    },
  });
  const signalCodes = { SIGHUP: 129, SIGINT: 130, SIGQUIT: 131, SIGTERM: 143 };
  const signalHandlers = Object.entries(signalCodes)
    .map(([signal, code]) => [signal, () => controller.quit(code)]);
  process.once('exit', controller.stop);
  for (const [signal, handler] of signalHandlers) process.on(signal, handler);
  emitKeypressEvents(stdin);
  controller.start();
}

if (require.main === module) main();
module.exports = { createTerminalController, frameRows, renderFrame, FRAME_ROWS, MIN_COLUMNS };
