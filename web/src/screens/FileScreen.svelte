<script>
  import { onMount, untrack } from 'svelte';
  import { query } from '../lib/api.js';
  import { createSaver } from '../lib/saver.js';
  import { tree } from '../lib/tree.svelte.js';
  import Notice from '../ui/Notice.svelte';

  // Most of the app's code is the editor, so it comes with the first note.
  const loadEditor = () =>
    import('../editor/Editor.svelte').catch(() => {
      throw new Error('the editor did not load. Reload the page.');
    });

  // The screen is recreated for each path, so it never changes under it.
  let { path, onedit } = $props();
  const file = untrack(() => path);

  let Editor = $state.raw(null);
  let content = $state(null);
  let status = $state('');
  let problem = $state('');
  let conflict = $state(false);
  let generation = $state(0);
  let saver = null;
  let editor = $state();
  let loading = false;

  async function load() {
    loading = true;
    try {
      const [data, module] = await Promise.all([query('file', { path: file }), loadEditor()]);
      Editor = module.default;
      saver?.close();
      saver = createSaver({
        path: file,
        rev: data.rev,
        collect: () => editor?.flush(),
        onStatus: (s, message = '') => ([status, problem] = [s, message]),
        onConflict: () => (conflict = true),
      });
      change = changeFor(saver);
      content = data.content;
      conflict = false;
      problem = '';
      status = '';
      generation++;
    } catch (error) {
      problem = error.message;
    } finally {
      loading = false;
    }
  }

  // Picks up what an agent, or a move that rewrote links, wrote meanwhile.
  async function refresh() {
    if (loading) return;
    if (!saver) return load();
    const { version } = saver;
    try {
      const data = await query('file', { path: file });
      // What is being typed or saved right now wins; a real conflict shows on saving.
      saver.collect();
      if (data.rev !== version && saver.version === version && !saver.dirty) await load();
    } catch {
      // the file may be gone; the tree shows that
    }
  }

  // Each loaded copy gets its own handler, tied to its saver.
  const changeFor = (own) => (next) => {
    content = next;
    onedit();
    own.change(next);
  };
  let change = $state.raw(null);

  // The tree is read again when the window gets the focus and after every change.
  $effect(() => {
    tree.nodes;
    untrack(refresh);
  });

  onMount(() => {
    return () => {
      // The editor hands over its last change while it is destroyed, after this.
      queueMicrotask(() => saver?.close());
    };
  });
</script>

<article>
  {#if conflict}
    <Notice title="This file changed somewhere else.">
      <span>Your last edit was not saved. Copy it before reloading.</span>
      <button class="btn ink" onclick={load}>Reload</button>
    </Notice>
  {:else if problem}
    <Notice title={status === 'error' ? 'Not saved:' : 'Cannot open:'}>{problem}</Notice>
  {/if}

  {#if content !== null}
    {#key generation}
      <Editor bind:this={editor} {content} path={file} onchange={change} />
    {/key}
  {/if}

  <p class="status muted small" role="status">{status === 'saving' ? 'Saving' : status === 'saved' ? 'Saved' : ''}</p>
</article>

<style>
  article {
    --before: 4rem;
    --after: 4rem;
    display: flex;
    flex-direction: column;
    gap: 1.125rem;
    max-width: calc(var(--column) + 8rem);
    min-height: 100%;
    margin: 0 auto;
    padding: var(--top) var(--after) 0 var(--before);
  }

  /* Stays in view at the end of a long note. */
  .status {
    position: sticky;
    bottom: 0;
    width: fit-content;
    min-height: 2.5rem;
    margin-top: auto;
    padding: 0.5rem 0.75rem 0.75rem 0;
  }

  .status:not(:empty) {
    background: var(--night);
  }

  /* A narrow pane keeps the margin where the block handle shows. */
  @container view (max-width: 43.75rem) {
    article {
      --before: 3.75rem;
      --after: 1.25rem;
      padding-top: 2.5rem;
    }
  }

  @media (hover: none), (max-width: 43.75rem) {
    @container view (max-width: 43.75rem) {
      article {
        --before: 1.25rem;
      }
    }
  }

  @media (max-width: 43.75rem) {
    article {
      padding-top: 0.75rem;
    }
  }
</style>
