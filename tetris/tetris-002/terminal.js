const readline = require('node:readline');
const {Game, WIDTH, HEIGHT} = require('./game');

const colors = {I: 46, J: 44, L: 43, O: 103, S: 42, T: 45, Z: 41};
const controls = '←/→ Move · ↑ Rotate · ↓ Soft drop · Space Hard drop · Q Quit';

// Leave the last column unused so drawing never triggers terminal autowrap.
const minColumns = WIDTH * 2 + 3;
const minRows = HEIGHT + 4;
const canFitBoard = (columns, rows) => columns >= minColumns && rows >= minRows;

function frame(game, {columns, rows}) {
  if (rows < 1) return [];
  if (!canFitBoard(columns, rows)) {
    const message = `${game.over ? 'Game over · ' : ''}Resize to ${minColumns}×${minRows} · Q quits`;
    return [message.slice(0, Math.max(0, columns - 1))];
  }
  const middle = game.visibleBoard().map(row => '│' + row.map(kind =>
    kind === '.' ? '  ' : `\x1b[${colors[kind]}m  \x1b[0m`).join('') + '│');
  const status = `${game.over ? 'Game over · ' : ''}Score: ${game.score}`;
  return [status.slice(0, columns - 1), '┌' + '─'.repeat(WIDTH * 2) + '┐', ...middle,
    '└' + '─'.repeat(WIDTH * 2) + '┘', columns > controls.length ? controls : '←→ Move ↑ ↻ ↓⇩ ␣⇊ Q'];
}

// Input must emit readline-style keypress events. The CLI wires the decoder.
function startSession({input, output, game = new Game(),
  schedule = setInterval, cancel = clearInterval, onStop = () => {}}) {
  const wasRaw = Boolean(input.isRaw);
  const wasFlowing = input.readableFlowing === true;
  let timer;
  let running = true;
  let rawModeAttempted = false;
  let resumeAttempted = false;
  let screenEntryAttempted = false;

  function stopGravity() {
    if (timer === undefined) return;
    cancel(timer);
    timer = undefined;
  }

  function draw() {
    if (!running) return;
    const lines = frame(game, {columns: output.columns, rows: output.rows});
    output.write('\x1b[H\x1b[J' + lines.join('\r\n'));
    if (game.over) stopGravity();
  }

  function cleanup(notify = false) {
    running = false;
    const errors = [];
    function attempt(action) {
      try {
        action();
      } catch (error) {
        errors.push(error);
      }
    }
    attempt(stopGravity);
    attempt(() => input.off('keypress', keypress));
    attempt(() => output.off('resize', draw));
    if (rawModeAttempted) attempt(() => input.setRawMode(wasRaw));
    if (resumeAttempted) attempt(() => input.pause());
    if (screenEntryAttempted) attempt(() => output.write('\x1b[0m\x1b[?25h\x1b[?1049l'));
    if (notify) attempt(onStop);
    return errors;
  }

  function stop() {
    if (!running) return;
    const errors = cleanup(true);
    if (errors.length === 1) throw errors[0];
    if (errors.length > 1) throw new AggregateError(errors, 'Tetris session cleanup failed');
  }

  function keypress(_, key) {
    if (!running || !key) return;
    if (key.name === 'q' || key.name === 'escape' || (key.ctrl && key.name === 'c')) {
      stop();
      return;
    }
    if (game.over || !canFitBoard(output.columns, output.rows)) return;
    switch (key.name) {
      case 'left': game.move(-1, 0); break;
      case 'right': game.move(1, 0); break;
      case 'up': game.rotate(); break;
      case 'down': game.step(true); break;
      case 'space': game.hardDrop(); break;
      default: return;
    }
    draw();
  }

  try {
    rawModeAttempted = true;
    input.setRawMode(true);
    resumeAttempted = !wasFlowing;
    input.on('keypress', keypress);
    input.resume();
    output.on('resize', draw);
    screenEntryAttempted = true;
    output.write('\x1b[?1049h\x1b[?25l');
    if (!game.over) {
      timer = schedule(() => {
        if (!running || game.over || !canFitBoard(output.columns, output.rows)) return;
        game.step();
        draw();
      }, 550);
    }
    draw();
  } catch (error) {
    // Rollback is best effort; don't replace the original startup failure.
    cleanup();
    throw error;
  }
  return stop;
}

function main() {
  const {stdin, stdout} = process;
  if (!stdin.isTTY || !stdout.isTTY) {
    console.error('Tetris requires an interactive terminal.');
    process.exitCode = 1;
    return;
  }

  readline.emitKeypressEvents(stdin);
  const handlers = [['exit', () => stop()]];
  for (const [signal, code] of [['SIGHUP', 129], ['SIGINT', 130], ['SIGTERM', 143]]) {
    handlers.push([signal, () => {
      process.exitCode = code;
      stop();
    }]);
  }
  const stop = startSession({input: stdin, output: stdout, onStop() {
    for (const [event, handler] of handlers) process.off(event, handler);
  }});
  for (const [event, handler] of handlers) process.once(event, handler);
}

if (require.main === module) main();

module.exports = {frame, startSession};
