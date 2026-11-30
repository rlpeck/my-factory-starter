import { emitKeypressEvents } from 'node:readline';
import { frame } from './display.js';
import { Game } from './game.js';

const { stdin, stdout } = process;

if (!stdin.isTTY || !stdout.isTTY) {
  console.error('Tetris needs an interactive terminal.');
  process.exitCode = 1;
} else {
  play();
}

function play() {
  const game = new Game();
  const wasRaw = stdin.isRaw;
  let timer;
  let screenOpen = false;

  function restore() {
    clearInterval(timer);
    stdin.setRawMode(wasRaw);
    stdin.pause();
    if (screenOpen) stdout.write('\x1b[?25h\x1b[?1049l');
  }

  function draw() {
    stdout.write(`\x1b[H\x1b[2J${frame(game)}`);
    if (game.over) clearInterval(timer);
  }

  process.once('exit', restore);
  for (const [signal, status] of [['SIGINT', 130], ['SIGTERM', 143], ['SIGHUP', 129]]) {
    process.once(signal, () => process.exit(status));
  }
  emitKeypressEvents(stdin);
  stdin.setRawMode(true);
  screenOpen = true;
  stdout.write('\x1b[?1049h\x1b[?25l');
  stdin.on('keypress', (_, key = {}) => {
    if (key.name === 'q' || key.name === 'escape') process.exit(0);
    if (key.ctrl && key.name === 'c') process.exit(130);
    if (game.over) return;
    switch (key.name) {
      case 'left': game.move(-1, 0); break;
      case 'right': game.move(1, 0); break;
      case 'up': game.rotate(); break;
      case 'down': game.tick(true); break;
      case 'space': game.hardDrop(); break;
      default: return;
    }
    draw();
  });
  timer = setInterval(() => {
    game.tick();
    draw();
  }, 650);
  draw();
}
