<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    level = 'h2',
    heading,
    meta,
    actions,
  }: {
    level?: 'h2' | 'h3'
    heading: string
    meta?: Snippet
    actions?: Snippet
  } = $props()
</script>

<div class="section-header">
  <svelte:element this={level}>{heading}</svelte:element>
  {#if meta}{@render meta()}{/if}
  {#if actions}<div class="actions">{@render actions()}</div>{/if}
</div>

<style>
  .section-header {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .section-header > :global(h2),
  .section-header > :global(h3) {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
</style>
