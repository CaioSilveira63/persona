<script>
  import { post } from '../lib/api.js';
  import Field from '../ui/Field.svelte';
  import Notice from '../ui/Notice.svelte';
  import EntryLayout from './EntryLayout.svelte';

  let { onlogin } = $props();
  let username = $state('');
  let password = $state('');
  let error = $state('');
  let busy = $state(false);

  async function submit(event) {
    event.preventDefault();
    busy = true;
    error = '';
    try {
      await post('login', { username, password });
      onlogin();
    } catch (e) {
      error = e.message;
    }
    busy = false;
  }
</script>

<EntryLayout title="Persona" phoneArt>
  {#snippet intro()}Your context, for every AI you use.{/snippet}
  <form onsubmit={submit}>
    {#if error}<Notice title={error} />{/if}
    <Field label="Username" autocomplete="username" bind:value={username} required />
    <Field label="Password" type="password" autocomplete="current-password" bind:value={password} required />
    <button class="btn light" disabled={busy}>Sign in</button>
  </form>
</EntryLayout>
