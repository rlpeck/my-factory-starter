import { emitKeypressEvents } from 'node:readline';
import { Game } from './game.js';
import { canFit, render } from './render.js';

const { stdin, stdout, stderr, env } = process;

if (!stdin.isTTY || !stdout.isTTY) {
  stderr.write('Tetris needs an interactive terminal.\n');
  process.exitCode = 1;
} else {
  play();
}

function play() {
  const game = new Game();
  const wasRaw = stdin.isRaw;
  let color = !env.NO_COLOR;
  let timer;
  let alternate = false;

  function draw() {
    const frame = render(game, { cols: stdout.columns, rows: stdout.rows, color });
    // No trailing newline: the last display row is also the last terminal row.
    stdout.write('\x1b[H' + frame.replaceAll('\n', '\r\n') + '\x1b[J');
  }

  function quit(code) {
    clearInterval(timer);
    stdin.off('keypress', keypress);
    stdout.off('resize', draw);
    stdin.pause();
    restore();
    process.exitCode = code;
  }

  function restore() {
    if (stdin.isRaw !== wasRaw) stdin.setRawMode(wasRaw);
    if (alternate) {
      stdout.write('\x1b[0m\x1b[?1049l\x1b[?25h');
      alternate = false;
    }
  }

  function keypress(_text, key = {}) {
    if ((key.ctrl && key.name === 'c') || key.name === 'q') return quit(0);
    if (key.name === 'm') color = !color;
    else {
      if (game.gameOver || !canFit(stdout.columns, stdout.rows)) return;
      switch (key.name) {
        case 'left': game.move(-1); break;
        case 'right': game.move(1); break;
        case 'up': game.rotate(); break;
        case 'down': game.softDrop(); break;
        case 'space': game.hardDrop(); break;
        default: return;
      }
    }
    draw();
  }

  process.on('exit', restore);
  for (const [signal, code] of [['SIGINT', 130], ['SIGTERM', 143], ['SIGHUP', 129]]) {
    process.once(signal, () => quit(code));
  }
  emitKeypressEvents(stdin);
  stdin.setRawMode(true);
  stdin.on('keypress', keypress);
  stdout.on('resize', draw);
  alternate = true;
  stdout.write('\x1b[?1049h\x1b[?25l');
  draw();
  timer = setInterval(() => {
    if (!game.gameOver && canFit(stdout.columns, stdout.rows)) {
      game.tick();
      draw();
    }
  }, 500);
}
