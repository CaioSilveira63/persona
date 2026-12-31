import assert from 'node:assert/strict';
import { test } from 'node:test';
import { freePath, isImage, size } from '../src/lib/files.js';

test('a new file never takes the name of another, nor of a note', () => {
  const taken = new Set(['a/photo.jpg', 'a/photo 2.jpg']);
  const free = (name) => freePath('a', name, (path) => taken.has(path));
  assert.equal(free('photo.jpg'), 'a/photo 3.jpg');
  assert.equal(free('x/y.pdf'), 'a/x-y.pdf');
  assert.equal(free('notes.md'), 'a/notes.txt');
  assert.equal(freePath('', 'plain', () => false), 'plain');
});

test('sizes and images', () => {
  assert.equal(size(5 * 2 ** 30), '5 GB');
  assert.equal(size(1.5 * 2 ** 20), '1.5 MB');
  assert.equal(size(900), '900 bytes');
  assert.ok(isImage('a/b.PNG') && !isImage('a/b.svg') && !isImage('a/png'));
});
