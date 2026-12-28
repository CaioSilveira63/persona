<script>
  import { onMount } from 'svelte';
  import Toasts from './Toasts.svelte';

  // A lilac panel over the page. The browser keeps the focus inside it.
  let { label, width = '30rem', onclose, children } = $props();
  let dialog;

  onMount(() => {
    let gone = false;
    dialog.showModal();
    dialog.querySelector('[data-focus]')?.focus();
    const closed = () => gone || onclose();
    dialog.addEventListener('close', closed);
    return () => {
      gone = true;
      dialog.close(); // gives the focus back to where it was
    };
  });
</script>

<dialog
  bind:this={dialog}
  class="panel"
  aria-label={label}
  style:max-width="min({width}, 100% - 2rem)"
  onmousedown={(event) => event.target === dialog && onclose()}
>
  <div class="content">{@render children()}</div>
  <!-- An open dialog blocks everything outside it, messages included. -->
  <Toasts />
</dialog>

<style>
  dialog {
    width: 100%;
    max-height: calc(100dvh - 2rem);
    padding: 0;
    border: 0;
    overflow: auto;
  }

  dialog::backdrop {
    background: rgb(5 5 28 / 0.72);
  }

  .content {
    display: flex;
    flex-direction: column;
    gap: 1.125rem;
    padding: 1.5rem 1.75rem 1.75rem;
  }
</style>
