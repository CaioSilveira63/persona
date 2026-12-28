// Saves one open file, one write at a time, each on the version it replaces.
import { put } from './api.js';

const DELAY = 800;
const active = new Set();

// collect asks the editor for what was typed since it last reported.
export function createSaver({ path, rev, collect, onStatus, onConflict }) {
  let version = rev;
  let pending = null;
  let timer = null;
  let chain = Promise.resolve();
  let broken = false;
  let closed = false;
  let writing = false;

  function flush() {
    clearTimeout(timer);
    chain = chain.then(async () => {
      if (pending === null || broken) return;
      const content = pending;
      pending = null;
      onStatus('saving');
      writing = true;
      try {
        // keepalive lets a small last save finish while the page closes.
        const reply = await put('file', { path, content, version }, { keepalive: content.length < 30000 });
        version = reply.rev;
        onStatus(pending === null ? 'saved' : 'saving');
      } catch (error) {
        pending ??= content;
        if (error.status === 409) {
          broken = true;
          onConflict();
        }
        onStatus('error', error.message);
      } finally {
        writing = false;
      }
    });
    return chain;
  }

  const saver = {
    collect,
    change(content) {
      if (closed) return;
      pending = content;
      onStatus('saving');
      clearTimeout(timer);
      timer = setTimeout(flush, DELAY);
    },
    flush() {
      collect();
      return flush();
    },
    get version() {
      return version;
    },
    get dirty() {
      return pending !== null || writing;
    },
    close() {
      const last = flush();
      closed = true;
      return last.finally(() => active.delete(saver));
    },
  };
  active.add(saver);
  return saver;
}

/** Writes everything pending, before an action that depends on saved files. */
export const flushAll = () => Promise.all([...active].map((s) => s.flush()));

window.addEventListener('beforeunload', (event) => {
  for (const saver of active) saver.collect();
  if ([...active].some((s) => s.dirty)) {
    flushAll();
    event.preventDefault();
  }
});
