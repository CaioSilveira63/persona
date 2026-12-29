<script>
  import { onMount } from 'svelte';
  import { get, whenSignedOut } from './lib/api.js';
  import { closeAll, ui } from './lib/ui.svelte.js';
  import ConsentScreen from './screens/ConsentScreen.svelte';
  import Login from './screens/Login.svelte';
  import SetupScreen from './screens/SetupScreen.svelte';
  import Shell from './screens/Shell.svelte';
  import Toasts from './ui/Toasts.svelte';

  // These screens stand alone: they need no session.
  const setup = location.pathname === '/setup';
  const consent = location.pathname === '/oauth/authorize';
  let user = $state(undefined); // undefined while checking, null when signed out

  async function check() {
    try {
      user = await get('session');
    } catch {
      user = null;
    }
  }

  whenSignedOut(() => {
    closeAll();
    user = null;
  });
  onMount(() => {
    if (!setup && !consent) check();
  });
</script>

{#if setup}
  <SetupScreen />
{:else if consent}
  <ConsentScreen />
{:else if user === null}
  <Login onlogin={check} />
{:else if user}
  <Shell {user} />
{/if}

{#if !ui.dialog && !ui.history}<Toasts />{/if}
