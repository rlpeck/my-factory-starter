import { renderDisplay } from './display.js';

const { stdin, stdout } = process;
const terminal = Boolean(stdout.isTTY);
const wasRaw = Boolean(stdin.isRaw);
let stopped = false;

function quit() {
  if (stopped) return;
  stopped = true;
  if (stdin.isTTY) stdin.setRawMode(wasRaw);
  stdin.removeListener('data', onInput);
  stdin.pause();
  if (terminal) stdout.write('\x1b[?25h\x1b[?1049l');
  process.removeListener('SIGINT', quit);
  process.removeListener('SIGTERM', quit);
}

function onInput(input) {
  if (/[qQ\x03]/.test(input.toString())) quit();
}

process.once('SIGINT', quit);
process.once('SIGTERM', quit);
stdin.once('end', quit);
process.once('exit', quit);
if (stdin.isTTY) stdin.setRawMode(true);
stdin.on('data', onInput);
stdin.resume();
// Avoid scrolling the final line on a 24-row terminal.
stdout.write(terminal
  ? `\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H${renderDisplay().replaceAll('\n', '\r\n')}`
  : `${renderDisplay()}\n`);
