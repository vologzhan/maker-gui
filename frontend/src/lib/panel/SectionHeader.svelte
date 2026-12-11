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
    gap: 8px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }
</style>
