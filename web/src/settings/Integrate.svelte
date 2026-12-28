<script>
  import { copy } from '../lib/toast.svelte.js';
  import Icon from '../ui/Icon.svelte';
  import { guides } from './guides.js';

  let { url, onkey } = $props();
  const link = $derived(url + '/mcp');
</script>

{#snippet guide(title, content)}
  <details name="guide">
    <summary>{title}<Icon name="down" /></summary>
    <div class="steps">{@render content()}</div>
  </details>
{/snippet}

<section class="panel">
  <h2>Connect an AI</h2>
  <p>Add this link to your AI app. It opens Persona, where you sign in and give the connection a name.</p>
  <div class="link">
    <code>{link}</code>
    <button class="btn ink" onclick={() => copy(link, 'Link copied')}><Icon name="copy" size={16} />Copy link</button>
  </div>
</section>

<div>
  {#each guides as { title, steps } (title)}
    {#snippet list()}
      <ol>
        {#each steps(link) as step}
          <li>
            {step.text}
            {#if step.code}
              <div class="code">
                <code>{step.code}</code>
                <button class="icon-btn" aria-label="Copy" title="Copy" onclick={() => copy(step.code)}><Icon name="copy" size={16} /></button>
              </div>
            {/if}
          </li>
        {/each}
      </ol>
    {/snippet}
    {@render guide(title, list)}
  {/each}
  {#snippet key()}
    <p>Create an access key and add it to the app as an <code>Authorization</code> header. It lasts 90 days.</p>
    <button class="btn" onclick={onkey}><Icon name="plus" size={16} />Create an access key</button>
  {/snippet}
  {@render guide('Apps that cannot open a sign-in page', key)}
</div>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    gap: 0.875rem;
    padding: 1.375rem 1.75rem 1.625rem;
  }

  h2 {
    font-size: 2rem;
  }

  .panel p {
    max-width: 38em;
    font-size: 1.0625rem;
  }

  .link {
    display: flex;
    flex-wrap: wrap;
  }

  .link code {
    flex: 1 1 16rem;
    min-width: 0;
    padding: 0.75rem 1rem;
    background: var(--starlight);
    font-size: 1rem;
    line-height: 1.5rem;
    overflow-wrap: anywhere;
  }

  .link .btn {
    min-height: 3rem;
    padding: 0 1.25rem;
  }

  details + details {
    border-top: 1px solid var(--line);
  }

  summary {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 3rem;
    font-size: 1.0625rem;
    cursor: pointer;
    list-style: none;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  details[open] summary :global(svg) {
    transform: rotate(180deg);
  }

  .steps {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.75rem;
    max-width: 44rem;
    padding: 0.25rem 0 1.25rem;
  }

  ol {
    width: 100%;
    padding-left: 1.25rem;
  }

  li + li {
    margin-top: 0.75rem;
  }

  .code {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-top: 0.5rem;
    padding: 0.25rem 0.25rem 0.25rem 0.875rem;
    background: var(--field);
  }

  .code code {
    flex: 1;
    min-width: 0;
    font-size: 0.875rem;
    overflow-wrap: anywhere;
  }
</style>
