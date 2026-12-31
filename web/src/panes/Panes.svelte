<script>
  import { isNote } from '../lib/files.js';
  import { follow } from '../lib/router.svelte.js';
  import { screen, screenKey } from '../lib/screen.js';
  import FileScreen from '../screens/FileScreen.svelte';
  import ProjectScreen from '../screens/ProjectScreen.svelte';
  import ProjectsScreen from '../screens/ProjectsScreen.svelte';
  import SettingsScreen from '../screens/SettingsScreen.svelte';
  import StoredScreen from '../screens/StoredScreen.svelte';
  import VaultScreen from '../screens/VaultScreen.svelte';
  import Divider from './Divider.svelte';
  import DropZones from './DropZones.svelte';
  import TabBar from './TabBar.svelte';
  import { keep, paneOf, stacked, tabsOf, work } from './work.svelte.js';

  let { user } = $props();

  // Every screen is a direct child of one grid, in an order that never changes:
  // a tab keeps its scroll and its undo when it moves to another pane.
  const opened = new Set();
  const views = $derived.by(() => {
    for (const pane of work.panes) if (pane.active) opened.add(pane.active);
    return work.tabs.filter((t) => opened.has(t.id)).sort((a, b) => a.id - b.id);
  });

  const down = $derived(stacked());
  const template = $derived.by(() => {
    if (work.phone) return 'minmax(0, 1fr) / minmax(0, 1fr)';
    const sizes = work.panes.map((p) => `minmax(0, ${p.size * 100}fr)`);
    return down ? `${sizes.map((s) => 'auto ' + s).join(' 0.5rem ')} / minmax(0, 1fr)` : `auto minmax(0, 1fr) / ${sizes.join(' 0.5rem ')}`;
  });

  // The grid cell of a pane's bar (0), its content (1) or the divider after it (2).
  function area(id, part) {
    if (work.phone) return '1 / 1';
    const at = work.panes.findIndex((p) => p.id === id);
    if (down) return `${at * 3 + part + 1} / 1`;
    return part === 2 ? `1 / ${at * 2 + 2} / 3` : `${part + 1} / ${at * 2 + 1}`;
  }

  const visible = (tab) => paneOf(tab.pane).active === tab.id && (!work.phone || tab.pane === work.focus);

  // The first tab continues the left edge of its pane, so no corner goes there.
  const joined = (pane) => tabsOf(pane.id)[0]?.id === pane.active;
  // The pane under the divider hides the end of the one above it.
  const above = (id) => down && work.panes.at(-1).id !== id;

  function focus(pane) {
    if (work.focus === pane) return;
    work.focus = pane;
    follow({ replace: false });
  }
</script>

<div class="panes" style:grid-template={template} bind:clientWidth={work.width}>
  {#each views as tab (tab.id + screenKey(tab.url))}
    {const current = $derived(screen(tab.url))}
    <section
      class={['view', { hidden: !visible(tab), joined: joined(paneOf(tab.pane)), above: above(tab.pane), framed: !work.phone }]}
      inert={!visible(tab)}
      style:grid-area={area(tab.pane, 1)}
      onpointerdowncapture={() => focus(tab.pane)}
      onfocusincapture={() => focus(tab.pane)}
    >
      <div class="sheet">
        {#if current.name === 'file' && !isNote(current.path)}
          <StoredScreen path={current.path} />
        {:else if current.name === 'file'}
          <FileScreen path={current.path} onedit={() => keep(tab.id)} />
        {:else if current.name === 'vault'}
          <VaultScreen entry={current.entry} />
        {:else if current.name === 'settings'}
          <SettingsScreen {user} />
        {:else if current.name === 'project'}
          <ProjectScreen path={current.path} />
        {:else}
          <ProjectsScreen />
        {/if}
      </div>
    </section>
  {/each}

  {#if !work.phone}
    {#each work.panes as pane, i (pane.id)}
      <div class="cell" style:grid-area={area(pane.id, 0)} onpointerdowncapture={() => focus(pane.id)}><TabBar {pane} /></div>
      {#if !pane.active}
        <button class={['empty', 'muted', { above: above(pane.id) }]} style:grid-area={area(pane.id, 1)} onclick={() => focus(pane.id)}>Open something from the sidebar</button>
      {/if}
      {#if i < work.panes.length - 1}
        <div class="cell" style:grid-area={area(pane.id, 2)}><Divider index={i} /></div>
      {/if}
      {#if work.dragging}
        <div class="cell" style:grid-area={area(pane.id, 1)}><DropZones {pane} /></div>
      {/if}
    {/each}
  {/if}
</div>

<style>
  .panes {
    display: grid;
    min-width: 0;
    min-height: 0;
  }

  .view {
    container: view / inline-size;
    position: relative;
    min-width: 0;
    min-height: 0;
    overflow-y: auto;
  }

  .sheet {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    min-height: 100%;
    background: var(--night);
  }

  .sheet > :global(*) {
    width: 100%;
  }

  /* The top corners stay in place. The bottom ones belong to the content, so a
     long page runs off the screen and the frame closes where it ends. */
  .framed {
    border-radius: var(--round) var(--round) 0 0;
  }

  .framed.joined {
    border-top-left-radius: 0;
  }

  .framed .sheet {
    min-height: calc(100% - 0.5rem);
    margin-bottom: 0.5rem;
    border-radius: 0 0 var(--round) var(--round);
  }

  .framed.above {
    border-bottom-left-radius: var(--round);
    border-bottom-right-radius: var(--round);
  }

  .framed.above .sheet {
    min-height: 100%;
    margin-bottom: 0;
  }

  /* Not display: none, which would lose the scroll. */
  .hidden {
    visibility: hidden;
  }

  .cell {
    display: grid;
    min-width: 0;
    min-height: 0;
  }

  .empty {
    margin-bottom: 0.5rem;
    border-radius: var(--round);
    background: var(--night);
    cursor: default;
  }

  .empty.above {
    margin-bottom: 0;
  }
</style>
