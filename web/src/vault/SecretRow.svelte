<script>
  import { post } from '../lib/api.js';
  import { ago } from '../lib/time.js';
  import { copy, failed } from '../lib/toast.svelte.js';
  import { ask } from '../lib/ui.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import { editSecret } from './edit.js';

  let { secret, highlighted, onchange } = $props();
  let value = $state(null);

  const read = async () => (await post('vault/reveal', { name: secret.name })).value;

  async function toggle() {
    try {
      value = value === null ? await read() : null;
    } catch (error) {
      failed(error);
    }
  }

  async function copyValue() {
    try {
      await copy(value ?? (await read()), 'Secret copied');
    } catch (error) {
      failed(error);
    }
  }

  async function replace() {
    if (await editSecret(secret)) {
      value = null;
      onchange();
    }
  }

  async function remove() {
    const yes = await ask({ title: `Delete ${secret.name}?`, description: 'This cannot be undone.', confirm: 'Delete', danger: true });
    if (!yes) return;
    try {
      await post('vault/delete', { name: secret.name });
      onchange();
    } catch (error) {
      failed(error);
    }
  }
</script>

{#snippet action(label, icon, run)}
  <button class="icon-btn" aria-label={label} title={label} onclick={run}><Icon name={icon} /></button>
{/snippet}

<li class={{ highlighted }}>
  <div class="text">
    <div class="name">{secret.name}</div>
    <div>{secret.description}</div>
    <div class="muted small">changed {ago(secret.updated)}</div>
    {#if value !== null}<pre>{value}</pre>{/if}
  </div>
  <div class="actions">
    {@render action(value === null ? 'Show' : 'Hide', value === null ? 'eye' : 'eye-off', toggle)}
    {@render action('Copy value', 'copy', copyValue)}
    {@render action('Replace value', 'edit', replace)}
    {@render action('Delete', 'trash', remove)}
  </div>
</li>

<style>
  li {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem 1.5rem;
    padding: 1.125rem 0;
    border-top: 1px solid var(--line);
  }

  .highlighted {
    margin: 0 -1rem;
    padding: 1.125rem 1rem;
    background: var(--lilac);
    color: var(--ink);
    --muted: var(--ink);
    --focus: var(--ink);
  }

  .text {
    flex: 1 1 18rem;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .name {
    font-size: 1.25rem;
    font-weight: 600;
  }

  .actions {
    display: flex;
    margin-left: -0.5rem;
  }

  pre {
    margin-top: 0.75rem;
    padding: 0.75rem 0.875rem;
    background: var(--field);
    color: var(--starlight);
    font-size: 0.875rem;
    white-space: pre-wrap;
  }
</style>
