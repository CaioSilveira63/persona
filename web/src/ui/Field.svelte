<script>
  import Icon from './Icon.svelte';

  let { label, help, type = 'text', options, value = $bindable(), ...rest } = $props();
  const id = $props.id();
  let shown = $state(false);
</script>

<div class={['field', { check: type === 'checkbox' }]}>
  <label for={id}>{label}</label>
  {#if options}
    <select {id} bind:value {...rest}>
      {#each options as option (option.value)}<option value={option.value}>{option.text}</option>{/each}
    </select>
  {:else if type === 'textarea'}
    <textarea {id} rows="3" bind:value {...rest}></textarea>
  {:else if type === 'checkbox'}
    <input {id} type="checkbox" bind:checked={value} {...rest} />
  {:else if type === 'password'}
    <div class="secret">
      <input {id} type={shown ? 'text' : 'password'} bind:value {...rest} />
      <button type="button" aria-label={shown ? 'Hide password' : 'Show password'} onclick={() => (shown = !shown)}>
        <Icon name={shown ? 'eye-off' : 'eye'} />
      </button>
    </div>
  {:else}
    <input {id} autocapitalize="off" bind:value {...rest} />
  {/if}
  {#if help}<span class="muted small">{help}</span>{/if}
</div>

<style>
  .field {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  label {
    font-size: 0.875rem;
    font-weight: 500;
  }

  .check {
    flex-direction: row-reverse;
    align-items: center;
    justify-content: flex-end;
    gap: 0.75rem;
  }

  .check label {
    font-size: 1rem;
  }

  .check input {
    flex-shrink: 0;
    width: 1.25rem;
    height: 1.25rem;
    accent-color: var(--blue);
  }

  input:not([type='checkbox']),
  select,
  textarea {
    width: 100%;
    height: 3rem;
    padding: 0 0.875rem;
    border: 0;
    border-radius: 0;
    background: var(--input);
    color: var(--input-text);
    font: inherit;
    font-size: 1rem;
  }

  textarea {
    height: auto;
    padding: 0.75rem 0.875rem;
    resize: vertical;
  }

  ::placeholder {
    color: var(--placeholder);
    opacity: 1;
  }

  /* The browser's own fill color would break the palette. */
  input:-webkit-autofill {
    -webkit-text-fill-color: var(--input-text);
    box-shadow: inset 0 0 0 100px var(--input);
  }

  .secret {
    position: relative;
  }

  .secret input {
    padding-right: 3rem;
  }

  .secret button {
    position: absolute;
    inset: 0 0 0 auto;
    display: grid;
    place-items: center;
    width: 3rem;
    color: var(--input-text);
  }
</style>
