const readline = require('node:readline');
const { PassThrough } = require('node:stream');
const { Game } = require('./game');

const SIGNAL_CODES = { SIGINT: 130, SIGTERM: 143, SIGHUP: 129 };

function startSession({ input, output, scheduler, signals, game = new Game(), onQuit = () => {} }) {
  const wasRaw = Boolean(input.isRaw);
  const wasFlowing = input.readableFlowing === true;
  // Keep readline's decoder and listener hooks off the caller-owned stream.
  const keySource = new PassThrough();
  const signalHandlers = Object.entries(SIGNAL_CODES).map(([signal, code]) => [signal, () => quit(code)]);
  let timer;
  let cleaned = false;

  function stopGravity() {
    if (timer === undefined) return;
    scheduler.clearInterval(timer);
    timer = undefined;
  }

  function draw() {
    const frame = [
      `Tetris   Score: ${game.score}`,
      ...game.displayBoard().map(row => `|${row.map(cell => cell ?? '.').join('')}|`),
      game.gameOver ? 'Game over! Q: quit' : 'Arrows: move/rotate  Space: drop  Q: quit',
    ];
    output.write(`\x1b[H${frame.join('\x1b[K\r\n')}\x1b[K`);
    if (game.gameOver) stopGravity();
  }

  function cleanup() {
    if (cleaned) return;
    cleaned = true;
    stopGravity();
    input.removeListener('data', onData);
    keySource.removeListener('keypress', onKey);
    keySource.destroy();
    for (const [signal, handler] of signalHandlers) signals?.removeListener(signal, handler);
    signals?.removeListener('exit', cleanup);
    input.setRawMode(wasRaw);
    if (!wasFlowing) input.pause();
    output.write('\x1b[?25h\x1b[?1049l');
  }

  function quit(code = 0) {
    if (cleaned) return;
    cleanup();
    onQuit(code);
  }

  function onData(chunk) {
    if (!cleaned) keySource.write(chunk);
  }

  function onKey(_, key = {}) {
    if (key.ctrl && key.name === 'c') return quit(130);
    if (key.name === 'q' || key.name === 'escape') return quit();
    if (game.gameOver) return;
    switch (key.name) {
      case 'left': game.move(-1); break;
      case 'right': game.move(1); break;
      case 'up': game.rotate(); break;
      case 'down': game.step(); break;
      case 'space': game.hardDrop(); break;
      default: return;
    }
    draw();
  }

  for (const [signal, handler] of signalHandlers) signals?.on(signal, handler);
  signals?.on('exit', cleanup);
  keySource.on('keypress', onKey);
  readline.emitKeypressEvents(keySource);
  input.setRawMode(true);
  output.write('\x1b[?1049h\x1b[?25l\x1b[2J');
  input.on('data', onData);
  input.resume();
  draw();
  if (!game.gameOver) {
    timer = scheduler.setInterval(() => {
      game.step();
      draw();
    }, 500);
  }
  return { stop: cleanup };
}

module.exports = { startSession };
