<script>
  import Icon from '../ui/Icon.svelte';

  let { x, y, onmark } = $props();
  const marks = [
    ['strong', 'Bold', 'bold'],
    ['emphasis', 'Italic', 'italic'],
    ['strike_through', 'Strikethrough', 'strike'],
    ['inlineCode', 'Code', 'code'],
    ['link', 'Link', 'link'],
  ];
</script>

<div class="floating" popover="manual" {@attach (node) => node.showPopover()} style:left="{x}px" style:top="{y}px" role="toolbar" aria-label="Format" tabindex="-1" onmousedown={(e) => e.preventDefault()}>
  {#each marks as [name, label, icon]}
    <button aria-label={label} title={label} onclick={() => onmark(name)}><Icon name={icon} /></button>
  {/each}
</div>

<style>
  div {
    position: fixed;
    inset: auto;
    margin: 0;
    padding: 0;
    display: flex;
  }

  button {
    display: grid;
    place-items: center;
    width: 2.75rem;
    height: 2.75rem;
  }

  button:hover {
    background: var(--raised-hover);
  }
</style>
