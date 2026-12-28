<script>
  import { follow } from '../lib/router.svelte.js';
  import { canSplit, move, split, stacked, tabsOf, work } from './work.svelte.js';

  // Over a pane while a tab is dragged: the middle takes the tab, a side splits.
  let { pane } = $props();
  let zone = $state(null);

  const down = $derived(stacked() || work.width < 880);
  // Splitting off the only tab of a pane would change nothing.
  const splits = $derived(canSplit() && !(tabsOf(pane.id).length === 1 && tabsOf(pane.id)[0].id === work.dragging));

  function hover(event) {
    event.preventDefault();
    const box = event.currentTarget.getBoundingClientRect();
    const at = down ? (event.clientY - box.top) / box.height : (event.clientX - box.left) / box.width;
    zone = splits && at < 0.25 ? 'before' : splits && at > 0.75 ? 'after' : 'all';
  }

  function drop(event) {
    event.preventDefault();
    const id = work.dragging;
    const target = zone === 'all' ? pane.id : split(pane.id, zone === 'before');
    work.dragging = null;
    if (zone !== 'all' || !tabsOf(pane.id).some((t) => t.id === id)) move(id, target);
    follow();
  }
</script>

<div class="zones" role="presentation" ondragover={hover} ondragleave={() => (zone = null)} ondrop={drop}>
  {#if zone}<div class={['zone', zone, { down }]}></div>{/if}
</div>

<style>
  .zones {
    position: relative;
    z-index: 10;
  }

  .zone {
    position: absolute;
    inset: 0;
    border-radius: var(--round);
    background: rgb(189 178 247 / 0.22);
    pointer-events: none;
  }

  .before {
    right: 50%;
  }

  .after {
    left: 50%;
  }

  .before.down {
    inset: 0 0 50%;
  }

  .after.down {
    inset: 50% 0 0;
  }
</style>
