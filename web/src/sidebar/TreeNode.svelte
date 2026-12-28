<script>
  import { base } from '../lib/paths.js';
  import { openFile, openProject, toSide } from '../lib/router.svelte.js';
  import { look, project as find, setExpanded, toggle, tree } from '../lib/tree.svelte.js';
  import { activeTab, keep } from '../panes/work.svelte.js';
  import { openMenu } from '../lib/ui.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import TreeNode from './TreeNode.svelte';

  let { node, depth, selected, forceOpen } = $props();
  const open = $derived(node.dir && (forceOpen || tree.expanded.includes(node.path)));
  const project = $derived(node.dir ? find(node.path) : undefined);
  const on = $derived(selected === node.path);
  const colors = $derived(on ? look(node.path) : null);

  // A folder only expands or collapses; a project also has a home, and a file opens.
  function activate(event) {
    if (project) {
      setExpanded(node.path, true);
      openProject(node.path, toSide(event));
    } else if (node.dir) toggle(node.path);
    else openFile(node.path, toSide(event));
  }

  function menu(event) {
    event.preventDefault();
    event.stopPropagation();
    const box = event.currentTarget.getBoundingClientRect();
    openMenu(node, event.clientX || box.right, event.clientY || box.bottom);
  }
</script>

<div role="treeitem" aria-expanded={node.dir ? open : undefined} aria-selected={on}>
  <div
    class={['line', { selected: on, file: !node.dir }]}
    style:--indent="{0.75 + depth * 1.125}rem"
    style:background={colors?.background}
    style:color={colors?.color}
    oncontextmenu={menu}
    role="presentation"
  >
    {#if node.dir}
      <button class="chevron" tabindex="-1" aria-hidden="true" onclick={() => toggle(node.path)}>
        <Icon name={open ? 'down' : 'right'} size={14} />
      </button>
    {/if}
    <button class="name" onclick={activate} ondblclick={() => (project || !node.dir) && keep(activeTab()?.id)}>
      {#if project}<span class="square" style:background={on ? 'currentColor' : project.look.background}></span>{/if}
      <span class="label">{base(node.path)}</span>
    </button>
    <button class="more" aria-label="Actions for {base(node.path)}" onclick={menu}><Icon name="more" size={16} /></button>
  </div>
  {#if open}
    <div role="group">
      {#each node.children as child (child.path)}
        <TreeNode node={child} depth={depth + 1} {selected} {forceOpen} />
      {/each}
    </div>
  {/if}
</div>

<style>
  .line {
    display: flex;
    align-items: stretch;
    height: 2rem;
  }

  .line:not(.selected):hover {
    background: #1b1753;
  }

  .file:not(.selected) {
    color: var(--soft);
  }

  .selected {
    --focus: currentColor;
    font-weight: 600;
  }

  button:focus-visible {
    outline-offset: -2px;
  }

  .chevron {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    width: calc(var(--indent) + 1.625rem);
    padding-left: calc(var(--indent) + 0.25rem);
  }

  .name {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.5rem;
    min-width: 0;
    text-align: left;
    -webkit-touch-callout: none;
  }

  .file .name {
    padding-left: calc(var(--indent) + 1.625rem);
  }

  .square {
    flex-shrink: 0;
    width: 0.625rem;
    height: 0.625rem;
  }

  .label {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .more {
    flex-shrink: 0;
    padding: 0 0.75rem;
    opacity: 0;
  }

  .selected .more,
  .line:hover .more,
  .more:focus-visible {
    opacity: 1;
  }

  @media (hover: none), (max-width: 43.75rem) {
    .line {
      height: 2.75rem;
    }

    .more {
      opacity: 1;
    }
  }
</style>
