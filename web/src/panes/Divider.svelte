<script>
  import { stacked, work } from './work.svelte.js';

  // Between two panes: dragging it gives room from one to the other.
  let { index } = $props();
  let start = null;

  const least = 0.15;

  function shift(amount) {
    const [a, b] = [work.panes[index], work.panes[index + 1]];
    const sum = a.size + b.size;
    a.size = Math.min(sum * (1 - least), Math.max(sum * least, amount));
    b.size = sum - a.size;
  }

  function down(event) {
    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);
    const frame = event.currentTarget.parentElement;
    const total = work.panes.reduce((n, p) => n + p.size, 0);
    start = {
      at: stacked() ? event.clientY : event.clientX,
      size: work.panes[index].size,
      unit: total / (stacked() ? frame.clientHeight : frame.clientWidth),
    };
  }

  function drag(event) {
    if (start) shift(start.size + ((stacked() ? event.clientY : event.clientX) - start.at) * start.unit);
  }

  function key(event) {
    const step = { ArrowLeft: -0.05, ArrowUp: -0.05, ArrowRight: 0.05, ArrowDown: 0.05 }[event.key];
    if (!step) return;
    event.preventDefault();
    shift(work.panes[index].size * (1 + step));
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
<div
  class={{ stacked: stacked() }}
  role="separator"
  tabindex="0"
  aria-label="Resize panes"
  aria-orientation={stacked() ? 'horizontal' : 'vertical'}
  onpointerdown={down}
  onpointermove={drag}
  onpointerup={() => (start = null)}
  onpointercancel={() => (start = null)}
  ondblclick={() => shift((work.panes[index].size + work.panes[index + 1].size) / 2)}
  onkeydown={key}
></div>

<style>
  div {
    position: relative;
    cursor: col-resize;
    touch-action: none;
  }

  .stacked {
    cursor: row-resize;
  }

  /* Easier to grab than it looks. */
  div::after {
    content: '';
    position: absolute;
    z-index: 6;
    inset: 0 -4px;
  }

  .stacked::after {
    inset: -4px 0;
  }

  div:hover,
  div:active {
    background: var(--line);
  }
</style>
