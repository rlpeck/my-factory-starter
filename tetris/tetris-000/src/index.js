import { emitKeypressEvents } from 'node:readline';
import { renderBoard } from './display.js';
import { spawnPiece } from './pieces.js';

const { stdin, stdout } = process;
const activePiece = spawnPiece();
stdout.write(`${renderBoard(activePiece)}\n`);

if (stdin.isTTY) {
  const wasRaw = stdin.isRaw;
  emitKeypressEvents(stdin);
  stdin.setRawMode(true);
  stdin.resume();

  function cleanup() {
    stdin.setRawMode(Boolean(wasRaw));
    stdin.pause();
    stdin.removeListener('keypress', onKey);
    process.removeListener('SIGINT', cleanup);
    process.removeListener('SIGTERM', cleanup);
  }

  function onKey(text, key) {
    if (text?.toLowerCase() === 'q' || key?.name === 'escape' ||
        (key?.ctrl && key.name === 'c')) {
      cleanup();
    }
  }

  stdin.on('keypress', onKey);
  process.once('SIGINT', cleanup);
  process.once('SIGTERM', cleanup);
}
