<script>
  import { base, parent } from '../lib/paths.js';
  import { follow } from '../lib/router.svelte.js';
  import { screen } from '../lib/screen.js';
  import Icon from '../ui/Icon.svelte';
  import { canSplit, close, closePane, keep, move, show, split, stacked, tabsOf, work } from './work.svelte.js';

  let { pane } = $props();
  const tabs = $derived(tabsOf(pane.id));
  let over = $state(null); // the tab a dragged one would go before; 0 is the end
  const titles = { projects: 'Projects', vault: 'Vault', settings: 'Settings', home: 'Projects' };

  const nameOf = (tab) => {
    const { name, path } = screen(tab.url);
    return path ? base(path) : titles[name];
  };

  // Files with the same name also show their folder.
  function folderOf(tab) {
    const name = nameOf(tab);
    if (!work.tabs.some((t) => t !== tab && nameOf(t) === name)) return '';
    const { path } = screen(tab.url);
    return path ? base(parent(path)) || '/' : '';
  }

  function then(action) {
    action();
    follow();
  }

  function select(tab) {
    show(tab);
    follow({ replace: false });
  }

  function start(event, tab) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', nameOf(tab));
    // Changing the page at once would cancel the drag.
    setTimeout(() => (work.dragging = tab.id));
  }

  function hover(event, before) {
    if (!work.dragging) return;
    event.preventDefault();
    event.stopPropagation();
    over = before;
  }

  function drop(event) {
    if (!work.dragging) return;
    event.preventDefault();
    const [id, before] = [work.dragging, over || null];
    work.dragging = over = null;
    then(() => move(id, pane.id, before));
  }

  // Keeps the active tab in view.
  let list;
  $effect(() => {
    if (pane.active) list.querySelector('[aria-selected=true]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class={['bar', { focused: work.focus === pane.id, several: work.panes.length > 1 }]}
  ondragover={(e) => hover(e, 0)}
  ondragleave={() => (over = null)}
  ondrop={drop}
>
  <div class="tabs" role="tablist" aria-label="Open tabs" bind:this={list}>
    {#each tabs as tab (tab.id)}
      <div
        class={['tab', { active: tab.id === pane.active, preview: tab.preview, over: over === tab.id }]}
        role="presentation"
        draggable="true"
        ondragstart={(e) => start(e, tab)}
        ondragend={() => (work.dragging = null)}
        ondragover={(e) => hover(e, tab.id)}
        onauxclick={(e) => e.button === 1 && then(() => close(tab.id))}
        ondblclick={() => keep(tab.id)}
      >
        <button class="name" role="tab" aria-selected={tab.id === pane.active} title={'/' + (screen(tab.url).path ?? nameOf(tab))} onclick={() => select(tab)}>
          <span class="label">{nameOf(tab)}</span>
          {#if folderOf(tab)}<span class="folder">{folderOf(tab)}</span>{/if}
        </button>
        <button class="close" aria-label="Close {nameOf(tab)}" title="Close" onclick={() => then(() => close(tab.id))}>
          <Icon name="close" size={12} />
        </button>
      </div>
    {/each}
    <span class={['end', { over: over === 0 }]}></span>
  </div>
  {#if !tabs.length && work.panes.length > 1}
    <button class="tool" aria-label="Close pane" title="Close pane" onclick={() => then(() => closePane(pane.id))}><Icon name="close" size={14} /></button>
  {:else if canSplit()}
    <button class="tool" aria-label="Split" title="Split" onclick={() => then(() => split(pane.id))}>
      <Icon name={stacked() || work.width < 880 ? 'split-down' : 'split'} size={16} />
    </button>
  {/if}
</div>

<style>
  .bar {
    display: flex;
    min-width: 0;
    height: 2.5rem;
    padding-top: 0.25rem;
  }

  .tabs {
    display: flex;
    flex: 1;
    min-width: 0;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .tab {
    position: relative;
    display: flex;
    flex: 0 1 auto;
    min-width: 7rem;
    max-width: 16rem;
    border-radius: var(--round) var(--round) 0 0;
    color: var(--muted);
    user-select: none;
  }

  .tab:hover {
    color: var(--starlight);
  }

  .active {
    background: var(--night);
    color: var(--soft);
  }

  .focused .active {
    color: var(--starlight);
  }

  /* The active tab flows into the content with a curve on each side. */
  .active::before,
  .active::after {
    content: '';
    position: absolute;
    bottom: 0;
    width: var(--round);
    height: var(--round);
    pointer-events: none;
  }

  .active::before {
    right: 100%;
    background: radial-gradient(circle at 0 0, transparent calc(var(--round) - 0.5px), var(--night) var(--round));
  }

  .active::after {
    left: 100%;
    background: radial-gradient(circle at 100% 0, transparent calc(var(--round) - 0.5px), var(--night) var(--round));
  }

  .several.focused .active {
    background: linear-gradient(var(--lilac), var(--lilac)) top / calc(100% - 2 * var(--round)) 2px no-repeat var(--night);
  }

  /* Room for the slant of the last letter, which overflow would cut. */
  .preview .label {
    margin-right: -0.25em;
    padding-right: 0.25em;
    font-style: italic;
  }

  .over {
    box-shadow: inset 3px 0 var(--sky);
  }

  .end {
    flex: 1 0 1rem;
  }

  .name {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.5rem;
    min-width: 0;
    padding-left: 1rem;
    font-size: 0.875rem;
    font-weight: 500;
    text-align: left;
  }

  .name:focus-visible,
  .close:focus-visible {
    outline-offset: -2px;
  }

  .label,
  .folder {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .folder {
    flex-shrink: 2;
    color: var(--muted);
    font-size: 0.75rem;
    font-weight: 400;
  }

  .close {
    display: grid;
    flex-shrink: 0;
    place-items: center;
    width: 2rem;
    opacity: 0;
  }

  .active .close,
  .tab:hover .close,
  .close:focus-visible {
    opacity: 0.7;
  }

  .close:hover {
    opacity: 1;
  }

  .tool {
    display: grid;
    flex-shrink: 0;
    place-items: center;
    width: 2.5rem;
    color: var(--muted);
  }

  .tool:hover {
    color: var(--starlight);
  }

  @media (hover: none) {
    .bar {
      height: 3rem;
    }

    .close {
      width: 2.5rem;
      opacity: 0.7;
    }

    .tool {
      width: 2.75rem;
    }
  }
</style>
