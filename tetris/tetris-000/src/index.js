import { emitKeypressEvents } from 'node:readline';
import { renderBoard } from './display.js';
import { createGame, fallDelay, hardDrop, move, rotate, step } from './game.js';

const { stdin, stdout } = process;
const game = createGame();
const display = () => renderBoard(game.activePiece, game.board, game);
stdout.write(`${display()}\n`);

if (stdin.isTTY) {
  const wasRaw = stdin.isRaw;
  emitKeypressEvents(stdin);
  stdin.setRawMode(true);
  stdin.resume();
  stdout.write('\x1b[?25l');
  let cleanedUp = false;
  const redraw = () => stdout.write(`\x1b[23A\r${display()}\n`);
  let timer;
  function scheduleFall() {
    timer = setTimeout(() => {
      if (step(game)) redraw();
      if (!cleanedUp) scheduleFall();
    }, fallDelay(game));
  }
  scheduleFall();

  function cleanup() {
    if (cleanedUp) return;
    cleanedUp = true;
    clearTimeout(timer);
    stdout.write('\x1b[0m\x1b[?25h');
    stdin.setRawMode(Boolean(wasRaw));
    stdin.pause();
    stdin.removeListener('keypress', onKey);
    process.removeListener('SIGINT', cleanup);
    process.removeListener('SIGTERM', cleanup);
    process.removeListener('exit', cleanup);
  }

  function onKey(text, key) {
    if (text?.toLowerCase() === 'q' || key?.name === 'escape' ||
        (key?.ctrl && key.name === 'c')) {
      cleanup();
      return;
    }
    const direction = key?.name === 'left' ? -1 : key?.name === 'right' ? 1 : 0;
    if ((direction && move(game, direction)) ||
        (key?.name === 'down' && step(game)) ||
        (key?.name === 'up' && rotate(game)) ||
        (key?.name === 'space' && hardDrop(game))) {
      redraw();
    }
  }

  stdin.on('keypress', onKey);
  process.once('SIGINT', cleanup);
  process.once('SIGTERM', cleanup);
  process.once('exit', cleanup);
}
