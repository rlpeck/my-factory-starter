import readline from 'node:readline';
import { renderDisplay } from './display.js';
import { createPiece } from './pieces.js';

const state = { activePiece: createPiece() };

// A redirected invocation produces a plain, finite snapshot for pipes and logs.
if (!process.stdin.isTTY || !process.stdout.isTTY) {
  console.log(renderDisplay(state));
} else {
  readline.emitKeypressEvents(process.stdin);
  process.stdin.setRawMode(true);
  process.stdin.resume();
  process.stdout.write('\x1b[?1049h\x1b[?25l\x1b[H' + renderDisplay(state));

  function quit() {
    process.exit(0);
  }

  process.stdin.on('keypress', (text, key) => {
    if (key?.name === 'q' || (key?.ctrl && key.name === 'c')) quit();
  });
  process.on('SIGINT', quit);
  process.on('SIGTERM', quit);
  process.on('exit', () => {
    process.stdin.setRawMode(false);
    process.stdout.write('\x1b[?25h\x1b[?1049l');
  });
}
