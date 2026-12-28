<script>
  import { dismiss, toasts } from '../lib/toast.svelte.js';
  import Icon from './Icon.svelte';

  let box;

  // Shown again for each message, which puts it above everything else.
  $effect(() => {
    const any = toasts.list.length;
    if (box.matches(':popover-open')) box.hidePopover();
    if (any) box.showPopover();
  });
</script>

<div class="toasts" bind:this={box} popover="manual" aria-live="polite">
  {#each toasts.list as toast (toast.id)}
    <div class={['toast', { error: toast.kind === 'error' }]} role="status">
      <span>{toast.title}</span>
      <button class="icon-btn" aria-label="Dismiss" onclick={() => dismiss(toast.id)}><Icon name="close" /></button>
    </div>
  {/each}
</div>

<style>
  .toast span::first-letter {
    text-transform: uppercase;
  }

  .toasts {
    inset: auto 1rem calc(1rem + env(safe-area-inset-bottom)) auto;
    width: min(25rem, 100% - 2rem);
    margin: 0;
    padding: 0;
    border: 0;
    background: none;
  }

  .toasts:popover-open {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .toast span {
    display: block;
  }

  .toast {
    --focus: var(--ink);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    min-height: 3rem;
    padding: 0.25rem 0.25rem 0.25rem 1.125rem;
    background: var(--starlight);
    color: var(--ink);
    font-weight: 500;
    overflow-wrap: anywhere;
  }

  .error {
    background: var(--danger-light);
  }
</style>
