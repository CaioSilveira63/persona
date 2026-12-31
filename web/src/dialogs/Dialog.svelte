<script>
  import { ui } from '../lib/ui.svelte.js';
  import Field from '../ui/Field.svelte';
  import Overlay from '../ui/Overlay.svelte';

  let values = $state({});

  $effect.pre(() => {
    values = Object.fromEntries((ui.dialog?.fields ?? []).map((f) => [f.name, f.value ?? '']));
  });

  const complete = $derived(ui.dialog?.fields.every((f) => f.optional || f.options || f.type === 'checkbox' || values[f.name]?.trim()));

  function submit(event) {
    event.preventDefault();
    if (complete) ui.dialog.done({ ...values });
  }
</script>

{#if ui.dialog}
  {#key ui.dialog}
    <Overlay label={ui.dialog.title} onclose={() => ui.dialog?.done(null)}>
      <h2>{ui.dialog.title}</h2>
      {#if ui.dialog.description}<p>{ui.dialog.description}</p>{/if}
      <form onsubmit={submit}>
        {#each ui.dialog.fields as { name, value, optional, ...field }, i (name)}
          <Field autocomplete="off" {...field} data-focus={i === 0 ? '' : undefined} bind:value={values[name]} />
        {/each}
        <div class="buttons">
          <button class="btn {ui.dialog.danger ? 'danger' : 'ink'}" disabled={!complete}>{ui.dialog.confirm ?? 'OK'}</button>
          <button type="button" class="btn bare" data-focus={ui.dialog.fields.length ? undefined : ''} onclick={() => ui.dialog.done(null)}>
            Cancel
          </button>
        </div>
      </form>
    </Overlay>
  {/key}
{/if}

<style>
  h2 {
    font-size: 2.125rem;
    letter-spacing: -0.04em;
  }

  p {
    margin-top: -0.375rem;
    font-size: 1rem;
    overflow-wrap: anywhere;
  }

  form {
    display: flex;
    flex-direction: column;
    gap: 1.125rem;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    padding-top: 0.375rem;
  }
</style>
