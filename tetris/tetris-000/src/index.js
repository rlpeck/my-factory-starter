import readline from 'node:readline';
import { renderDisplay } from './display.js';
import { restartGame, moveHorizontal, rotatePiece, dropPiece, hardDrop, togglePause } from './game.js';
import { getFallInterval } from './progression.js';

const state = {};
restartGame(state);

// A redirected invocation produces a plain, finite snapshot for pipes and logs.
if (!process.stdin.isTTY || !process.stdout.isTTY) {
  console.log(renderDisplay(state));
} else {
  let gravity;
  const previousRawMode = Boolean(process.stdin.isRaw);
  // Register before changing terminal state, including for startup failures.
  process.on('exit', () => {
    clearTimeout(gravity);
    try {
      process.stdin.setRawMode(previousRawMode);
    } finally {
      process.stdout.write('\x1b[?25h\x1b[?1049l');
    }
  });
  process.on('SIGINT', quit);
  process.on('SIGTERM', quit);
  process.on('SIGHUP', quit);
  process.stdin.on('end', quit);
  readline.emitKeypressEvents(process.stdin);
  process.stdin.setRawMode(true);
  process.stdin.resume();
  process.stdout.write('\x1b[?1049h\x1b[?25l\x1b[H' + renderDisplay(state));

  function redraw() {
    process.stdout.write('\x1b[H\x1b[J' + renderDisplay(state));
  }

  function scheduleGravity() {
    clearTimeout(gravity);
    if (state.gameOver || state.paused) return;
    gravity = setTimeout(() => {
      if (dropPiece(state)) redraw();
      scheduleGravity();
    }, getFallInterval(state));
  }
  scheduleGravity();

  function quit() {
    process.exit(0);
  }

  process.stdin.on('keypress', (text, key) => {
    if (key?.name === 'q' || (key?.ctrl && key.name === 'c')) quit();
    if (state.gameOver) {
      if (key?.name === 'r') {
        restartGame(state);
        redraw();
        scheduleGravity();
      }
      return;
    }
    if (key?.name === 'p') {
      togglePause(state);
      redraw();
      scheduleGravity();
      return;
    }
    if (state.paused) return;
    const direction = key?.name === 'left' ? -1 : key?.name === 'right' ? 1 : 0;
    const previousInterval = getFallInterval(state);
    const changed = key?.name === 'space'
      ? hardDrop(state)
      : key?.name === 'up'
        ? rotatePiece(state)
        : key?.name === 'down'
          ? dropPiece(state)
          : direction && moveHorizontal(state, direction);
    if (changed) redraw();
    if (state.gameOver || getFallInterval(state) !== previousInterval) scheduleGravity();
  });
}
