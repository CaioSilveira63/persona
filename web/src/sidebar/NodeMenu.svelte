<script>
  import * as actions from '../lib/actions.js';
  import { isNote } from '../lib/files.js';
  import { openFile } from '../lib/router.svelte.js';
  import { work } from '../panes/work.svelte.js';
  import { openHistory, ui } from '../lib/ui.svelte.js';

  let box = $state();
  let size = $state({ width: 0, height: 0 });
  const node = $derived(ui.menu?.node);

  const groups = $derived.by(() => {
    // A plain value: the options still need it after the menu is closed.
    const target = node;
    if (!target) return [];
    const create = [
      ['New note', () => actions.newNote(target.path)],
      ['New folder', () => actions.newFolder(target.path)],
      ['Add files…', () => actions.chooseFiles(target.path)],
    ];
    const open = [['Open', () => openFile(target.path)]];
    if (!work.phone) open.push(['Open to the side', () => openFile(target.path, { side: true })]);
    const history = ['History', () => openHistory(target.path)];
    if (!target.path) return [create, [history]];
    const change = [
      ['Rename', () => actions.rename(target)],
      ['Move to…', () => actions.moveTo(target)],
    ];
    if (isNote(target.path)) change.push(['Duplicate', () => actions.duplicate(target)]);
    const share = [
      ['Copy link', () => actions.copyLink(target)],
      ['Copy path', () => actions.copyPath(target)],
    ];
    if (!target.dir) share.push(['Download', () => actions.download(target)]);
    const end = [history];
    end.push(['Delete', () => actions.remove(target), true]);
    return [target.dir ? create : open, change, share, end];
  });

  const x = $derived(Math.max(4, Math.min(ui.menu?.x ?? 0, window.innerWidth - size.width - 4)));
  const y = $derived(Math.max(4, Math.min(ui.menu?.y ?? 0, window.innerHeight - size.height - 4)));

  const close = () => (ui.menu = null);

  $effect(() => {
    if (!ui.menu || !box) return;
    size = { width: box.offsetWidth, height: box.offsetHeight };
    const before = document.activeElement;
    box.focus({ preventScroll: true });
    return () => before?.isConnected && before.focus({ preventScroll: true });
  });

  function choose(run) {
    close();
    run();
  }

  function key(event) {
    const options = [...box.querySelectorAll('button')];
    const at = options.indexOf(document.activeElement);
    if (event.key === 'Escape' || event.key === 'Tab') close();
    else if (event.key === 'ArrowDown') options[(at + 1) % options.length].focus();
    else if (event.key === 'ArrowUp') options.at(at < 0 ? -1 : at - 1).focus();
    else return;
    event.preventDefault();
  }

  function outside(event) {
    if (ui.menu && !box?.contains(event.target)) close();
  }
</script>

<svelte:window onpointerdown={outside} onresize={close} onblur={close} />

{#if ui.menu}
  <div
    class="menu floating"
    role="menu"
    tabindex="-1"
    aria-label="Actions"
    bind:this={box}
    style:left="{x}px"
    style:top="{y}px"
    onkeydown={key}
    oncontextmenu={(event) => event.preventDefault()}
  >
    {#each groups as group}
      <div role="group">
        {#each group as [label, run, danger]}
          <button role="menuitem" class={{ danger }} onclick={() => choose(run)}>{label}</button>
        {/each}
      </div>
    {/each}
  </div>
{/if}

<style>
  .menu {
    position: fixed;
    z-index: 200;
    display: flex;
    flex-direction: column;
    width: 13rem;
    max-height: calc(100dvh - 8px);
    outline: 0;
  }

  [role='group'] {
    flex-shrink: 0;
  }

  [role='group'] + [role='group'] {
    border-top: 1px solid var(--raised-line);
  }

  button {
    display: block;
    width: 100%;
    height: 2.125rem;
    padding: 0 1rem;
    font-weight: 500;
    text-align: left;
  }

  button:hover,
  button:focus-visible {
    outline: 0;
    background: var(--raised-hover);
  }

  .danger {
    color: var(--danger-light);
  }

  .danger:hover,
  .danger:focus-visible {
    background: var(--danger);
    color: var(--starlight);
  }

  @media (hover: none), (max-width: 43.75rem) {
    button {
      height: 2.75rem;
    }
  }
</style>
