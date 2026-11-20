import readline from 'node:readline';
import { renderDisplay } from './display.js';
import { createPiece } from './pieces.js';

import { createBoard, moveHorizontal, rotatePiece, dropPiece, FALL_INTERVAL_MS } from './game.js';

const state = { board: createBoard(), activePiece: createPiece(), score: 0, lines: 0 };

// A redirected invocation produces a plain, finite snapshot for pipes and logs.
if (!process.stdin.isTTY || !process.stdout.isTTY) {
  console.log(renderDisplay(state));
} else {
  readline.emitKeypressEvents(process.stdin);
  process.stdin.setRawMode(true);
  process.stdin.resume();
  process.stdout.write('\x1b[?1049h\x1b[?25l\x1b[H' + renderDisplay(state));

  function redraw() {
    process.stdout.write('\x1b[H' + renderDisplay(state));
  }

  const gravity = setInterval(() => {
    if (dropPiece(state)) redraw();
  }, FALL_INTERVAL_MS);

  function quit() {
    process.exit(0);
  }

  process.stdin.on('keypress', (text, key) => {
    if (key?.name === 'q' || (key?.ctrl && key.name === 'c')) quit();
    const direction = key?.name === 'left' ? -1 : key?.name === 'right' ? 1 : 0;
    const changed = key?.name === 'up'
      ? rotatePiece(state)
      : key?.name === 'down'
        ? dropPiece(state)
        : direction && moveHorizontal(state, direction);
    if (changed) redraw();
  });
  process.on('SIGINT', quit);
  process.on('SIGTERM', quit);
  process.on('exit', () => {
    clearInterval(gravity);
    process.stdin.setRawMode(false);
    process.stdout.write('\x1b[?25h\x1b[?1049l');
  });
}
