<script>
  import { onMount } from 'svelte';
  import { get } from '../lib/api.js';
  import { failed } from '../lib/toast.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import SecretRow from '../vault/SecretRow.svelte';
  import { editSecret } from '../vault/edit.js';

  let { entry } = $props();
  let entries = $state(null);

  async function load() {
    try {
      entries = await get('vault');
    } catch (error) {
      failed(error);
    }
  }

  async function add() {
    if (await editSecret()) await load();
  }

  onMount(load);
</script>

<div class="page">
  <h1>Vault</h1>
  <div class="intro">
    <p>Passwords and keys, encrypted. Your agents can use them; every read is recorded.</p>
    <button class="btn blue" onclick={add}><Icon name="plus" size={16} />Add secret</button>
  </div>

  {#if entry && entries && !entries.some((e) => e.name === entry)}
    <p>There is no entry called {entry}.</p>
  {/if}

  {#if entries?.length}
    <ul>
      {#each entries as secret (secret.name)}
        <SecretRow {secret} highlighted={entry === secret.name} onchange={load} />
      {/each}
    </ul>
  {:else if entries}
    <p class="muted">Your vault is empty.</p>
  {/if}
</div>

<style>
  .intro {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 1rem 2.5rem;
  }

  .intro p {
    max-width: 34em;
    font-size: 1.125rem;
  }

  ul {
    padding: 0;
    list-style: none;
  }
</style>
