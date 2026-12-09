<script lang="ts">
  import type { Snippet } from 'svelte'

  /** Строка списка: содержимое слева, кнопки-иконки прижаты к правому краю (решение 2). */
  let { content, actions }: { content: Snippet; actions?: Snippet } = $props()
</script>

<div class="list-row">
  <div class="content">{@render content()}</div>
  {#if actions}<div class="actions">{@render actions()}</div>{/if}
</div>

<style>
  .list-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
  }
  .content {
    flex: 1;
    min-width: 0;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 4px;
    flex: none;
  }
</style>
