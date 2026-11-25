import { emitKeypressEvents } from 'node:readline';
import { Game } from './engine.js';
import { FRAME_HEIGHT, FRAME_WIDTH, renderFrame } from './renderer.js';

const { stdin, stdout } = process;
const GRAVITY_MS = 600;

if (!stdin.isTTY || !stdout.isTTY) {
  console.error('Tetris needs an interactive terminal.');
  process.exitCode = 1;
} else {
  play();
}

function play() {
  let game = new Game();
  let gravity;
  let stopped = false;
  const wasRaw = stdin.isRaw;
  const fits = () => stdout.rows >= FRAME_HEIGHT && stdout.columns >= FRAME_WIDTH;

  function draw() {
    const frame = fits()
      ? renderFrame(game).replaceAll('\n', '\r\n')
      : `Resize to ${FRAME_WIDTH}×${FRAME_HEIGHT} or press Q to quit`.slice(0, stdout.columns || 0);
    stdout.write(`\x1b[H\x1b[2J${frame}`);
  }

  function resetGravity() {
    clearInterval(gravity);
    gravity = setInterval(() => {
      if (!fits() || game.gameOver) return;
      game.tick();
      draw();
    }, GRAVITY_MS);
  }

  function onKey(_text, key) {
    if (!key) return;
    if (key.ctrl && key.name === 'c') return interrupt();
    if (key.name === 'q') return stop();
    if (!fits()) return;

    switch (key.name) {
      case 'left': game.move(-1); break;
      case 'right': game.move(1); break;
      case 'up': game.rotate(); break;
      case 'down': game.softDrop(); break;
      case 'space': game.hardDrop(); break;
      case 'r': game = new Game(); resetGravity(); break;
      default: return;
    }
    draw();
  }

  function stop() {
    if (stopped) return;
    stopped = true;
    clearInterval(gravity);
    stdin.off('keypress', onKey);
    stdin.off('end', stop);
    stdout.off('resize', draw);
    process.off('SIGINT', interrupt);
    process.off('SIGTERM', terminate);
    process.off('exit', stop);
    stdin.setRawMode(wasRaw);
    stdin.pause();
    stdout.write('\x1b[0m\x1b[?1049l\x1b[?25h');
  }

  function interrupt() {
    process.exitCode = 130;
    stop();
  }

  function terminate() {
    process.exitCode = 143;
    stop();
  }

  process.once('exit', stop);
  process.once('SIGINT', interrupt);
  process.once('SIGTERM', terminate);
  emitKeypressEvents(stdin);
  stdin.setRawMode(true);
  stdout.write('\x1b[?1049h\x1b[?25l');
  stdin.on('keypress', onKey);
  stdin.once('end', stop);
  stdin.resume();
  stdout.on('resize', draw);
  draw();
  resetGravity();
}
