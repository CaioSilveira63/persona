<script>
  import { onMount, untrack } from 'svelte';
  import Dialog from '../dialogs/Dialog.svelte';
  import HistoryModal from '../dialogs/HistoryModal.svelte';
  import { hasFiles } from '../lib/files.js';
  import { base } from '../lib/paths.js';
  import { follow, go, route, screen, start } from '../lib/router.svelte.js';
  import { exists, loadTree, reveal, tree } from '../lib/tree.svelte.js';
  import Panes from '../panes/Panes.svelte';
  import { closeWhere, store, work } from '../panes/work.svelte.js';
  import NodeMenu from '../sidebar/NodeMenu.svelte';
  import Sidebar from '../sidebar/Sidebar.svelte';
  import Icon from '../ui/Icon.svelte';

  let { user } = $props();
  const current = $derived(screen(route.pathname));

  const shown = $derived(current.path);
  // Only when another thing shows: its folder can still be collapsed.
  $effect(() => {
    if (shown) untrack(() => reveal(shown));
  });
  $effect(store);
  // A phone at / shows the sidebar; a larger window shows the open tab.
  $effect(() => {
    if (!work.phone && route.pathname === '/') follow();
  });

  // A file dropped where nothing takes it would replace the app.
  const keepOut = (event) => {
    if (hasFiles(event) && !event.defaultPrevented) {
      event.preventDefault();
      event.dataTransfer.dropEffect = 'none';
    }
  };

  onMount(() => {
    start();
    const asked = current.path;
    // What was deleted since the last visit does not come back as a tab.
    loadTree().then(() => {
      if (!tree.loaded) return;
      closeWhere((path) => path !== asked && !exists(path));
      follow();
    });
    // Agents change the tree while the app is in the background.
    window.addEventListener('focus', loadTree);
    return () => window.removeEventListener('focus', loadTree);
  });
</script>

<svelte:window ondragover={keepOut} ondrop={keepOut} />

<div class={['shell', { home: current.name === 'home' }]}>
  <aside><Sidebar {current} /></aside>
  <main>
    <header>
      <button class="icon-btn" aria-label="Back" onclick={() => go('/')}><Icon name="back" /></button>
      {#if current.name === 'file'}<span class="muted small">{base(current.path)}</span>{/if}
    </header>
    <Panes {user} />
  </main>
</div>

<NodeMenu />
<Dialog />
<HistoryModal />

<style>
  .shell {
    display: flex;
    height: 100%;
    height: 100dvh;
    background: var(--frame);
  }

  aside {
    flex-shrink: 0;
    width: 17.25rem;
    min-height: 0;
  }

  main {
    display: grid;
    flex: 1;
    grid-template: minmax(0, 1fr) / minmax(0, 1fr);
    min-width: 0;
    padding: 0 0.5rem 0 0;
  }

  header {
    display: none;
  }

  /* One view at a time on a phone: the sidebar is the home view. */
  @media (max-width: 43.75rem) {
    .shell {
      background: var(--night);
    }

    aside {
      display: none;
      width: 100%;
    }

    main {
      grid-template-rows: auto minmax(0, 1fr);
      padding: 0;
    }

    header {
      display: flex;
      align-items: center;
      gap: 0.25rem;
      min-width: 0;
      padding: 0.5rem 1.25rem 0.25rem 0.625rem;
    }

    header span {
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
    }

    .home aside {
      display: block;
    }

    .home main {
      display: none;
    }
  }
</style>
