<script>
  import { onMount, untrack } from 'svelte';
  import { addFiles } from '../lib/actions.js';
  import { choose, isNote } from '../lib/files.js';
  import { base, fromHref, href, parent } from '../lib/paths.js';
  import { openFile, toSide } from '../lib/router.svelte.js';
  import { tree } from '../lib/tree.svelte.js';
  import BlockHandle from './BlockHandle.svelte';
  import { addBelow, blockAt, blockOf } from './blocks.js';
  import { blocks } from './commands.js';
  import { createEditor } from './create.js';
  import { insert, reference } from './files.js';
  import FormatBar from './FormatBar.svelte';
  import { join, split } from './markdown.js';
  import { applyMark } from './marks.js';
  import { personaPlugin, suggestion } from './plugin.js';
  import Icon from '../ui/Icon.svelte';
  import SuggestMenu from './SuggestMenu.svelte';
  import './editor.css';

  let { content, path, onchange } = $props();
  const { head, body } = untrack(() => split(content));
  // Bound for this editor's life: after a reload, a late change must not reach
  // the new copy of the file.
  const report = untrack(() => onchange);

  let root;
  let box = $state();
  let editor = $state.raw(null);
  let emit = () => {};

  /** Reports what was typed in the last moments, without the usual wait. */
  export const flush = () => emit();
  let request = $state(null); // the "/" or "@" being typed
  let position = $state({ x: 0, y: 0 });
  let bar = $state(null);
  let index = $state(0);
  let dismissed = -1;
  let added = -1; // where the line made by + starts: its text searches the menu
  let hovered = $state.raw(null);
  let mouse = null;
  let frame = 0;

  const items = $derived.by(() => {
    if (!request) return [];
    const files = tree.nodes
      .filter((n) => !n.dir && n.path !== path && n.path.toLowerCase().includes(request.text))
      .slice(0, 30)
      .map((n) => ({ label: n.path, file: n.path }));
    if (request.kind === '@') return files;
    return blocks.filter((b) => (b.label + ' ' + b.words).toLowerCase().includes(request.text));
  });

  // On the line made by + the menu is open without a "/".
  function fromPlus({ selection: { $from, empty } }) {
    if (added < 0) return null;
    if (empty && $from.parent.type.name === 'paragraph' && $from.start() === added)
      return { kind: '/', text: $from.parent.textBetween(0, $from.parentOffset).toLowerCase(), from: added, to: $from.pos };
    added = -1;
    return null;
  }

  function add(pos) {
    const view = editor.view();
    const tr = addBelow(view.state, pos);
    added = tr.selection.from;
    dismissed = -1;
    hovered = null;
    view.focus();
    view.dispatch(tr);
  }

  function hover(event) {
    if (event.pointerType !== 'mouse' || event.buttons || !editor) return;
    mouse = event.clientY;
    frame ||= requestAnimationFrame(findHovered);
  }

  // Measures every block, so at most once per frame.
  function findHovered() {
    frame = 0;
    if (mouse === null || !editor) return;
    const block = blockAt(editor.view(), mouse);
    if (block?.pos !== hovered?.pos || block?.node !== hovered?.node) hovered = block;
  }

  function leave(event) {
    if (event.buttons) return;
    mouse = null;
    hovered = null;
  }

  function update(view) {
    const next = view.hasFocus() ? (suggestion(view.state) ?? fromPlus(view.state)) : null;
    if (next?.from !== request?.from || next?.text !== request?.text) index = 0;
    request = next && next.from !== dismissed ? next : null;
    if (request) {
      const at = view.coordsAtPos(request.from);
      const below = at.bottom + 264 < window.innerHeight;
      position = { x: Math.min(at.left, window.innerWidth - 264), y: below ? at.bottom + 4 : at.top - 4, above: !below };
    }
    const { from, to, empty } = view.state.selection;
    if (empty || !view.hasFocus()) return (bar = null);
    const start = view.coordsAtPos(from);
    const end = view.coordsAtPos(to);
    // Below the selection, clear of a phone's own copy menu.
    bar = { x: Math.max(4, Math.min(start.left, window.innerWidth - 224)), y: Math.min(end.bottom + 8, window.innerHeight - 48) };
  }

  function pick(item) {
    const view = editor.view();
    const { from, to } = request;
    request = null;
    added = -1;
    if (item.file) {
      if (!isNote(item.file)) {
        view.dispatch(view.state.tr.replaceWith(from, to, reference(view.state.schema, item.file)).setStoredMarks([]));
        return view.focus();
      }
      const mark = view.state.schema.marks.link.create({ href: href(item.file) });
      const text = view.state.schema.text(base(item.file).replace(/\.md$/, ''), [mark]);
      view.dispatch(view.state.tr.replaceWith(from, to, text).removeStoredMark(mark.type));
    } else {
      view.dispatch(view.state.tr.delete(from, to));
      if (item.files) return choose({ multiple: true }).then((files) => bring(files, from));
      item.run(editor);
    }
    view.focus();
  }

  /** Stores files beside the note and shows them in it. */
  async function bring(files, at) {
    const added = await addFiles(parent(path), files);
    if (added.length && editor) insert(editor.view(), added, at);
  }

  function key(event) {
    if (!request || !items.length) return false;
    if (event.key === 'ArrowDown') index = (index + 1) % items.length;
    else if (event.key === 'ArrowUp') index = (index - 1 + items.length) % items.length;
    else if (event.key === 'Enter' || event.key === 'Tab') pick(items[index]);
    else if (event.key === 'Escape') {
      dismissed = request.from;
      request = null;
    } else return false;
    return true;
  }

  function follow(link, event) {
    const target = fromHref(link);
    if (target !== null) openFile(target, toSide(event));
    else if (/^(https?|mailto):/i.test(link)) window.open(link, '_blank', 'noopener,noreferrer');
  }

  onMount(() => {
    let baseline = null;
    let last = null;
    let timer = null;
    let gone = false;

    // Opening a file must not rewrite it: only real edits are reported.
    emit = () => {
      clearTimeout(timer);
      timer = null;
      if (!editor || baseline === null) return;
      const next = editor.markdown();
      if (next === (last ?? baseline)) return;
      last = next;
      report(join(head, next));
    };

    const plugin = personaPlugin({
      onChange: () => {
        hovered = null;
        clearTimeout(timer);
        timer = setTimeout(() => emit(), 300);
      },
      onUpdate: update,
      onKey: key,
      // Later, as the editor also loses the focus while Svelte takes it away.
      onBlur: () => queueMicrotask(() => (request = null)),
      onLink: follow,
      onFiles: bring,
    });
    createEditor(root, body, [plugin]).then((created) => {
      if (gone) return created.destroy();
      editor = created;
      baseline = editor.markdown();
    });

    return () => {
      gone = true;
      if (timer) emit();
      editor?.destroy();
      editor = null;
    };
  });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="canvas" bind:this={box} onpointermove={hover} onpointerleave={leave}>
  <div class="prose" bind:this={root}></div>
  {#if hovered}
    <BlockHandle block={hovered} {box} view={editor.view()} onadd={add} onmoved={() => (hovered = null)} />
  {/if}
</div>
<button class="btn add" onmousedown={(e) => e.preventDefault()} onclick={() => add(blockOf(editor.view().state))}>
  <Icon name="plus" size={16} />Add block
</button>
<p class="hint muted small">Use + or type / to add a block, @ to link another file.</p>

{#if request && items.length}
  <SuggestMenu {items} {index} {...position} onpick={pick} />
{/if}
{#if bar}
  <FormatBar {...bar} onmark={(name) => applyMark(editor.view(), name)} />
{/if}

<style>
  /* Reaches into the page margin, where the handle of each block shows. */
  .canvas {
    position: relative;
    margin: 0 calc(-1 * var(--after)) 0 calc(-1 * var(--before));
    padding: 0 var(--after) 0 var(--before);
  }

  .add {
    display: none;
    align-self: flex-start;
  }

  /* No mouse, no handle: one button adds under the cursor's block. */
  @media (hover: none), (max-width: 43.75rem) {
    .add {
      display: inline-flex;
    }
  }
</style>
