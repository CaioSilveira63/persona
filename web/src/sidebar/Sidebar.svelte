<script>
  import { addFiles, chooseFiles, newFolder, newNote } from '../lib/actions.js';
  import { hasFiles } from '../lib/files.js';
  import { buildTree, filterTree } from '../lib/paths.js';
  import { go, toSide } from '../lib/router.svelte.js';
  import { tree } from '../lib/tree.svelte.js';
  import { openMenu } from '../lib/ui.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import TreeNode from './TreeNode.svelte';

  let { current } = $props();
  let search = $state('');

  const text = $derived(search.trim().toLowerCase());
  const root = $derived(buildTree(tree.nodes));
  const entries = $derived(text ? (filterTree(root, text)?.children ?? []) : root.children);

  function rootMenu(event) {
    event.preventDefault();
    openMenu({ path: '', dir: true }, event.clientX, event.clientY);
  }
  const drag = (event) => hasFiles(event) && event.preventDefault();

  function drop(event) {
    if (!hasFiles(event)) return;
    event.preventDefault();
    addFiles('', [...event.dataTransfer.files]);
  }
</script>

{#snippet item(label, icon, url, selected)}
  <button class={['item', { selected }]} aria-current={selected ? 'page' : undefined} onclick={(e) => go(url, toSide(e))}>
    <Icon name={icon} />
    {label}
  </button>
{/snippet}

<nav aria-label="Main">
  <p class="brand">Persona</p>

  <div>
    {@render item('Projects', 'grid', '/projects', current.name === 'projects')}
    {@render item('Vault', 'key', '/vault', current.name === 'vault')}
  </div>

  <label class="find">
    <Icon name="search" size={16} />
    <input type="search" aria-label="Find by name" placeholder="Find by name" autocomplete="off" bind:value={search} />
  </label>

  <div class="files" oncontextmenu={rootMenu} ondragover={drag} ondrop={drop} role="tree" tabindex="-1" aria-label="Files">
    <div class="heading muted small">
      <span>Files</span>
      <button class="icon-btn" aria-label="New note" title="New note" onclick={() => newNote('')}><Icon name="file" /></button>
      <button class="icon-btn" aria-label="New folder" title="New folder" onclick={() => newFolder('')}><Icon name="folder" /></button>
      <button class="icon-btn" aria-label="Add files" title="Add files" onclick={() => chooseFiles('')}><Icon name="upload" /></button>
    </div>
    {#each entries as node (node.path)}
      <TreeNode {node} depth={0} selected={current.path} forceOpen={!!text} />
    {/each}
    {#if tree.loaded && !entries.length}
      <p class="muted none">{text ? 'No file with that name' : 'No files yet'}</p>
    {/if}
  </div>

  {@render item('Settings', 'settings', '/settings', current.name === 'settings')}
</nav>

<style>
  nav {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    height: 100%;
    padding: 1.5rem 0 calc(1rem + env(safe-area-inset-bottom));
  }

  .brand {
    padding: 0 1.5rem 0.25rem;
    font: 500 1.875rem/1.1 var(--title);
    letter-spacing: -0.04em;
  }

  .item {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.75rem;
    width: 100%;
    height: 2.5rem;
    padding: 0 1.5rem;
    font-weight: 500;
    text-align: left;
  }

  .item:hover {
    background: #1b1753;
  }

  .item.selected {
    background: var(--starlight);
    color: var(--ink);
    font-weight: 600;
  }

  .item:focus-visible {
    outline-offset: -2px;
  }

  .item.selected:focus-visible {
    outline-color: var(--ink);
  }

  .find {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.625rem;
    height: 2.5rem;
    margin: 0 1rem;
    padding: 0 0.625rem;
    background: #1b1753;
    color: var(--muted);
  }

  .find:focus-within {
    outline: 2px solid var(--focus);
  }

  .find input {
    width: 100%;
    min-width: 0;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
    color: var(--starlight);
    font: inherit;
    appearance: none;
  }

  .find ::placeholder {
    color: var(--muted);
    opacity: 1;
  }

  .files {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding-bottom: 1rem;
  }

  .heading {
    display: flex;
    align-items: center;
    padding: 0 0.625rem 0 1.5rem;
  }

  .heading span {
    flex: 1;
    padding-top: 2px; /* centers the capital with the icons */
  }

  .none {
    padding: 0.5rem 1.5rem;
  }

  @media (max-width: 43.75rem) {
    .brand {
      font-size: 2.25rem;
    }

    .item,
    .find {
      height: 2.75rem;
    }

    /* Smaller text makes iOS zoom in on the field. */
    .find input {
      font-size: 1rem;
    }
  }
</style>
