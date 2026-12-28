import assert from 'node:assert/strict';
import test from 'node:test';
import { day, openTasks, withLooks } from '../src/lib/projects.js';

test('gives five projects five colors, whatever their order', () => {
  const projects = ['a', 'b', 'personal/c', 'd', 'e'].map((path) => ({ path }));
  const looks = withLooks(projects);
  assert.equal(new Set(looks.map((p) => p.look.background)).size, 5);
  const reversed = withLooks([...projects].reverse());
  for (const p of looks) assert.deepEqual(reversed.find((r) => r.path === p.path).look, p.look);
});

test('lists open tasks, high priority first and then oldest', () => {
  const task = (title, priority, created, status = 'open') => ({ title, priority, created, status });
  const tasks = [
    task('d', 'low', '2026-12-01T00:00:00'),
    task('c', 'normal', '2026-12-05T00:00:00'),
    task('b', 'normal', '2026-12-02T00:00:00'),
    task('x', 'high', '2026-12-01T00:00:00', 'done'),
    task('a', 'high', '2026-12-09T00:00:00'),
  ];
  assert.equal(openTasks({ tasks }).map((t) => t.title).join(''), 'abcd');
  assert.deepEqual(openTasks({}), []);
});

test('shows the day as written, with the year when it is another one', () => {
  const now = new Date(2026, 11, 27);
  assert.equal(day('2026-12-23T23:59:59', now), 'Dec 23');
  assert.equal(day('2025-01-01T00:00:00', now), 'Jan 1, 2025');
});
