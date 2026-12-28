<script>
  import Icon from '../ui/Icon.svelte';
  import { dropAt, move } from './blocks.js';

  // Sits in the margin beside the block under the mouse.
  let { block, box, view, onadd, onmoved } = $props();
  let drop = $state(null);
  let drag = null;

  const top = $derived.by(() => {
    const dom = view.nodeDOM(block.pos);
    const line = dom.matches('li') ? (dom.firstElementChild ?? dom) : dom;
    const style = getComputedStyle(line);
    const height = parseFloat(style.lineHeight) || 24;
    return line.getBoundingClientRect().top + parseFloat(style.paddingTop) + Math.min(height, line.offsetHeight || height) / 2 - box.getBoundingClientRect().top;
  });

  function place() {
    const at = dropAt(view, drag.y, drag.block);
    const frame = box.getBoundingClientRect();
    drop = at && { pos: at.pos, top: at.y - frame.top, left: at.rect.left - frame.left, width: at.rect.width };
  }

  // Dragging near an edge scrolls the note.
  function scroll() {
    if (!drag) return;
    const edge = box.closest('.view').getBoundingClientRect();
    const speed = drag.y < edge.top + 48 ? drag.y - edge.top - 48 : Math.max(0, drag.y - edge.bottom + 48);
    if (drag.started && speed) {
      box.closest('.view').scrollBy(0, speed / 4);
      place();
    }
    drag.frame = requestAnimationFrame(scroll);
  }

  function down(event) {
    if (event.button) return;
    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);
    drag = { block, from: event.clientY, y: event.clientY, started: false, dom: view.nodeDOM(block.pos) };
    drag.frame = requestAnimationFrame(scroll);
  }

  function moved(event) {
    if (!drag) return;
    drag.y = event.clientY;
    if (!drag.started && Math.abs(drag.y - drag.from) < 4) return;
    drag.started = true;
    place();
  }

  function end(finish) {
    if (!drag) return;
    cancelAnimationFrame(drag.frame);
    const { block: dragged, started } = drag;
    const target = drop;
    drag = drop = null;
    if (!finish || !started || !target) return;
    // An edit from elsewhere may have changed the note meanwhile.
    if (view.state.doc.nodeAt(dragged.pos) !== dragged.node) return;
    const tr = move(view.state, dragged.pos, target.pos);
    if (!tr) return;
    view.dispatch(tr);
    view.focus();
    onmoved();
  }

  $effect(() => () => drag && cancelAnimationFrame(drag.frame));
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && end(false)} />

<div class="handle" style:top="{top}px">
  <button tabindex="-1" aria-label="Add below" title="Add below" onmousedown={(e) => e.preventDefault()} onclick={() => onadd(block.pos)}>
    <Icon name="plus" />
  </button>
  <button
    class="grip"
    tabindex="-1"
    aria-label="Drag to move"
    title="Drag to move"
    onpointerdown={down}
    onpointermove={moved}
    onpointerup={() => end(true)}
    onpointercancel={() => end(false)}
  >
    <Icon name="grip" />
  </button>
</div>
{#if drop}<div class="drop" style:top="{drop.top}px" style:left="{drop.left}px" style:width="{drop.width}px"></div>{/if}

<style>
  .handle {
    position: absolute;
    left: 0.375rem;
    display: flex;
    color: var(--muted);
    transform: translateY(-50%);
  }

  button {
    display: grid;
    place-items: center;
    width: 1.5rem;
    height: 1.75rem;
  }

  button:hover {
    background: var(--field);
    color: var(--starlight);
  }

  .grip {
    cursor: grab;
    touch-action: none;
  }

  .grip:active {
    cursor: grabbing;
  }

  .drop {
    position: absolute;
    height: 3px;
    margin-top: -1px;
    background: var(--sky);
    pointer-events: none;
  }
</style>
