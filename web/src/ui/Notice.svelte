<script>
  let { title, children } = $props();
</script>

<div role="alert">
  <strong>{title}</strong>
  {@render children?.()}
</div>

<style>
  div {
    --focus: var(--ink);
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.25rem;
    padding: 0.875rem 1.25rem 1rem;
    background: var(--danger-light);
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  strong::first-letter {
    text-transform: uppercase;
  }

  strong {
    font-weight: 600;
  }

  div :global(.btn) {
    margin-top: 0.625rem;
  }
</style>
