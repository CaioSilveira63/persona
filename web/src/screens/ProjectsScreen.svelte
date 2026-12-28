<script>
  import { tree } from '../lib/tree.svelte.js';
  import Cover from '../projects/Cover.svelte';

  const active = $derived(tree.projects.filter((p) => p.status === 'active'));
</script>

<div class="projects">
  <h1>Active projects</h1>
  {#if active.length}
    <div class="covers">
      {#each active as project (project.path)}<Cover {project} />{/each}
    </div>
  {:else if tree.loaded}
    <p class="muted">No active projects. Your agents start them, and any folder with a project.json is one.</p>
  {/if}
</div>

<style>
  .projects {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    max-width: 100rem;
    margin: 0 auto;
    padding: var(--top) 1.5rem 4rem;
  }

  h1 {
    font-size: 1.875rem;
    letter-spacing: -0.03em;
  }

  .covers {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 23.75rem), 1fr));
    gap: 0.75rem;
  }

  @container view (max-width: 43.75rem) {
    .projects {
      gap: 1rem;
      padding: 2rem 0;
    }

    h1,
    p {
      padding: 0 1.25rem;
    }

    h1 {
      font-size: 2.25rem;
    }

    .covers {
      gap: 0.375rem;
    }
  }

  @media (max-width: 43.75rem) {
    .projects {
      padding-top: 0;
    }
  }
</style>
