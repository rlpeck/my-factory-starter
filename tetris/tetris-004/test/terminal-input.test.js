'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { keyAction } = require('../terminal');

test('the documented keys map to movement, rotation, drops and quit', () => {
  for (const [name, action] of Object.entries({
    left: 'left', right: 'right', up: 'rotate', down: 'softDrop',
    space: 'hardDrop', q: 'quit',
  })) {
    assert.equal(keyAction({ name }), action);
  }
  assert.equal(keyAction({ name: 'q', shift: true }), 'quit');
  assert.equal(keyAction({ name: 'c', ctrl: true }), 'quit');
});

test('unrelated keys and modified game controls are ignored', () => {
  assert.equal(keyAction(), undefined);
  assert.equal(keyAction({ name: 'escape' }), undefined);
  assert.equal(keyAction({ name: 'left', ctrl: true }), undefined);
  assert.equal(keyAction({ name: 'q', meta: true }), undefined);
});
