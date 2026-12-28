import assert from 'node:assert/strict';
import test from 'node:test';
import { join, split } from '../src/editor/markdown.js';

test('keeps the markdown agents expect', () => {
  assert.equal(join('', '- \\[ ] two\n\\[x y] z\n'), '- [ ] two\n[x y] z\n');
  assert.equal(join('', '```\n\\[a]\n```\n'), '```\n\\[a]\n```\n');
  assert.equal(join('', 'a\n\n<br />\n'), 'a\n\n');
  const { head, body } = split('---\nk: v\n---\ntext\n');
  assert.equal(head + body, '---\nk: v\n---\ntext\n');
});
