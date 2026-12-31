<script>
  import Icon from '../ui/Icon.svelte';

  // Above the line it hangs from its bottom, so a short list stays by the text.
  let { items, index, x, y, above = false, onpick } = $props();
  let list;

  $effect(() => list.children[index]?.scrollIntoView({ block: 'nearest' }));
</script>

<ul
  class="floating"
  popover="manual"
  {@attach (node) => node.showPopover()}
  bind:this={list}
  style:left="{x}px"
  style:top={above ? undefined : `${y}px`}
  style:bottom={above ? `${window.innerHeight - y}px` : undefined}
  role="listbox"
>
  {#each items as item, i (item.label)}
    <li role="option" aria-selected={i === index}>
      <button class={{ active: i === index }} onmousedown={(e) => (e.preventDefault(), onpick(item))}>
        {#if item.sign}<span class="sign">{item.sign}</span>{:else if item.icon}<Icon name={item.icon} />{/if}
        <span class="label">{item.label}</span>
        {#if item.keys}<span class="keys">{item.keys}</span>{/if}
      </button>
    </li>
  {/each}
</ul>

<style>
  ul {
    position: fixed;
    inset: auto;
    margin: 0;
    padding: 0;
    width: 16rem;
    max-height: 16rem;
    list-style: none;
  }

  button {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    width: 100%;
    min-height: 2.125rem;
    padding: 0.375rem 1rem;
    font-weight: 500;
    text-align: left;
  }

  .label {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .sign {
    width: 18px;
    font: 600 0.875rem/1 var(--title);
    text-align: center;
  }

  .keys {
    color: var(--muted);
    font: 0.8125rem var(--mono);
  }

  button.active,
  button:hover {
    background: var(--raised-hover);
  }
</style>
