<script lang="ts">
  import type { Snippet } from 'svelte'

  /** Заголовок раздела: h2 на страницах разделов, h3 внутри страниц; кнопки действий справа (TASK 1.7, 1.9). */
  let {
    level = 'h2',
    heading,
    actions,
  }: {
    level?: 'h2' | 'h3'
    heading: string
    actions?: Snippet
  } = $props()
</script>

<div class="section-header">
  <svelte:element this={level}>{heading}</svelte:element>
  {#if actions}<div class="actions">{@render actions()}</div>{/if}
</div>

<style>
  .section-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }
</style>
