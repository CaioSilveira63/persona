<script>
  import art from '../art/persona.svg';

  // The screens before the app: a cover and one column with a form.
  let { title, intro, phoneArt = false, children } = $props();
</script>

<div class="entry">
  <div class={['cover', { always: phoneArt }]}><img src={art} alt="" /></div>
  <main>
    <div>
      <header>
        <h1>{title}</h1>
        <p class="muted">{@render intro()}</p>
      </header>
      {@render children()}
    </div>
  </main>
</div>

<style>
  .entry {
    display: flex;
    height: 100%;
    overflow: auto;
  }

  .cover {
    position: sticky;
    top: 0;
    flex: 5 1 0;
    background: var(--lilac);
    overflow: hidden;
  }

  img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: left top;
  }

  main {
    flex: 4 1 0;
    display: flex;
    min-width: 25rem;
    height: fit-content;
    min-height: 100%;
    padding: 3rem 2.5rem;
  }

  main > div {
    display: flex;
    flex-direction: column;
    gap: 2rem;
    width: 100%;
    max-width: 22.5rem;
    margin: auto;
  }

  h1 {
    margin-left: -0.04em;
    font-size: 3.25rem;
    line-height: 1.05;
  }

  header p {
    margin-top: 0.75rem;
    font-size: 1rem;
  }

  main :global(form) {
    display: flex;
    flex-direction: column;
    gap: 1.125rem;
  }

  main :global(form > .btn) {
    min-height: 3rem;
    margin-top: 0.5rem;
    font-size: 1rem;
  }

  @media (max-width: 50rem) {
    .entry {
      flex-direction: column;
    }

    .cover {
      display: none;
    }

    .cover.always {
      position: relative;
      display: block;
      flex: 0 0 min(45%, 23.75rem);
    }

    img {
      object-position: left 12%;
    }

    main {
      flex: 1 0 auto;
      min-width: 0;
      min-height: 0;
      padding: 1.75rem 1.5rem 1.5rem;
    }

    main > div {
      gap: 1.5rem;
      margin: 0 auto;
    }

    h1 {
      font-size: 2.75rem;
    }
  }
</style>
