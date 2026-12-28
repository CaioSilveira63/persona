<script>
  import { base } from '../lib/paths.js';
  import { day, isWebAddress, openTasks, shortAddress } from '../lib/projects.js';
  import { project as find, tree } from '../lib/tree.svelte.js';
  import Rings from '../projects/Rings.svelte';
  import Notice from '../ui/Notice.svelte';

  // The home of a project: what its project.json says, sections with nothing left out.
  let { path } = $props();
  const project = $derived(find(path));
  const name = $derived(base(path));
  const tasks = $derived(project ? openTasks(project) : []);
  const labels = $derived(
    [
      ['Repos', project?.repos],
      ['Dev locations', project?.dev_locations],
    ].filter(([, list]) => list?.length),
  );
</script>

{#if project}
  <div class="page home">
    <header>
      <h1 style:--letters={name.length}>{name}</h1>
      {#if !project.error}
        <p>{project.description} <span class="muted">{project.status}</span></p>
      {/if}
    </header>

    {#if project.error}<Notice title="Cannot show this project:">{project.error}</Notice>{/if}

    {#if project.now}
      <section class="now" style:background={project.look.background} style:color={project.look.color}>
        <span class="art"><Rings {tasks} center={{ x: 205, y: 95, width: 320, height: 190 }} reach={125} step={24} core={16} /></span>
        <span class="at">Now, {day(project.now.at)}</span>
        <p class={{ long: project.now.text.length > 110 }}>{project.now.text}</p>
      </section>
    {/if}

    <div class="columns">
      {#if tasks.length || project.decisions?.length}
        <div class="main">
          {#if tasks.length}
            <section>
              <h2>Open tasks</h2>
              <ul class="rows">
                {#each tasks as task (task.created)}
                  <li class="task">
                    <div>
                      <div class={['title', { high: task.priority === 'high' }]}>{task.title}</div>
                      {#if task.description}<div class="muted text">{task.description}</div>{/if}
                    </div>
                    <span class="muted small">{task.priority === 'normal' ? '' : task.priority + ', '}{day(task.created)}</span>
                  </li>
                {/each}
              </ul>
            </section>
          {/if}
          {#if project.decisions?.length}
            <section>
              <h2>Decisions</h2>
              <ul class="rows">
                {#each project.decisions as decision (decision.created)}
                  <li class="decision">
                    <span class="muted small">{day(decision.created)}</span>
                    <span class="text">{decision.text}</span>
                  </li>
                {/each}
              </ul>
            </section>
          {/if}
        </div>
      {/if}
      {#if labels.length}
        <div class="side">
          {#each labels as [title, list] (title)}
            <section>
              <h2>{title}</h2>
              <ul>
                {#each list as item (item.label)}
                  <li>
                    <span class="muted small">{item.label}</span>
                    {#if isWebAddress(item.value)}
                      <a href={item.value} target="_blank" rel="noopener noreferrer">{shortAddress(item.value)}</a>
                    {:else if item.value}{item.value}{/if}
                  </li>
                {/each}
              </ul>
            </section>
          {/each}
        </div>
      {/if}
    </div>
  </div>
{:else if tree.loaded}
  <div class="page"><p>There is no project here.</p></div>
{/if}

<style>
  .home {
    --column: 72rem;
    container-type: inline-size;
    gap: 2rem;
  }

  h1 {
    margin-left: -0.04em;
    font-size: clamp(2.5rem, 165cqi / var(--letters), 8rem);
    letter-spacing: -0.055em;
    line-height: 1.05;
  }

  header p {
    margin-top: 1rem;
    font-size: 1.125rem;
    overflow-wrap: anywhere;
  }

  header span {
    margin-left: 0.75rem;
  }

  .now {
    position: relative;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 1.25rem;
    min-height: 11.875rem;
    padding: 1.25rem 1.75rem 1.625rem;
    overflow: hidden;
  }

  .art {
    position: absolute;
    right: 0;
    bottom: 0;
  }

  .now p {
    position: relative;
    max-width: 15em;
    font: 500 2.625rem/1.08 var(--title);
    letter-spacing: -0.04em;
    overflow-wrap: anywhere;
  }

  .now p.long {
    max-width: 28em;
    font-size: 1.5rem;
    line-height: 1.25;
    letter-spacing: -0.02em;
  }

  .at {
    position: relative;
    font-size: 0.875rem;
    font-weight: 500;
  }

  .columns {
    display: flex;
    flex-wrap: wrap;
    gap: 2.5rem 4.5rem;
  }

  .main {
    flex: 3 1 26rem;
    display: flex;
    flex-direction: column;
    gap: 2.25rem;
    min-width: 0;
  }

  .side {
    flex: 1 1 16rem;
    display: flex;
    flex-direction: column;
    gap: 2rem;
    min-width: 0;
  }

  h2 {
    margin-bottom: 0.375rem;
  }

  .text {
    white-space: pre-line;
    overflow-wrap: anywhere;
  }

  .task {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.875rem 0;
  }

  .task > div {
    min-width: 0;
  }

  .task > span {
    white-space: nowrap;
  }

  .title {
    font-size: 1.0625rem;
    line-height: 1.35;
    overflow-wrap: anywhere;
  }

  .high {
    font-weight: 600;
  }

  .decision {
    display: flex;
    align-items: baseline;
    gap: 1.25rem;
    padding: 0.75rem 0;
  }

  .decision > :first-child {
    flex: 0 0 auto;
    min-width: 3.25rem;
  }

  .side ul {
    padding: 0;
    list-style: none;
  }

  .side li {
    padding: 0.5rem 0;
    overflow-wrap: anywhere;
  }

  .side li span {
    display: block;
  }

  @container (max-width: 52rem) {
    .art {
      display: none;
    }
  }

  @container view (max-width: 43.75rem) {
    .home {
      gap: 1.5rem;
    }

    .now {
      gap: 0.5rem;
      min-height: 0;
      margin: 0 -1.25rem;
      padding: 0.875rem 1.25rem 1.125rem;
    }

    .now p {
      font-size: 1.75rem;
      line-height: 1.12;
    }

    .now p.long {
      font-size: 1.25rem;
    }

    header p {
      margin-top: 0.5rem;
      font-size: 1rem;
    }
  }
</style>
