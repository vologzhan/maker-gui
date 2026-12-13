<script lang="ts">
  import type { Snippet } from 'svelte'

  let { children }: { children: Snippet } = $props()
</script>

<div class="form-row">{@render children()}</div>

<style>
  .form-row {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 16rem), var(--field-max-width)));
    column-gap: 1rem;
    align-items: start;
  }
  .form-row :global(.field) {
    align-self: start;
  }
  .form-row :global(input[type='text']) {
    width: 100%;
  }
</style>
