<script lang="ts">
  import type { Snippet } from 'svelte'

  /**
   * Список как одна сетка (FAQ 10): колонки шириной по содержимому, последняя — кнопки.
   * Сетка шириной по содержимому, поэтому кнопки стоят сразу после самой длинной строки и выровнены по вертикали.
   * Строки — ListRow; columns — число колонок вместе с колонкой кнопок.
   */
  let { columns, empty = false, children }: { columns: number; empty?: boolean; children: Snippet } = $props()
</script>

{#if empty}
  <p class="hint">Пока пусто.</p>
{:else}
  <ul class="row-grid" style="grid-template-columns: repeat({columns}, max-content)">
    {@render children()}
  </ul>
{/if}

<style>
  .row-grid {
    display: grid;
    width: fit-content;
    max-width: 100%;
    column-gap: 16px;
    font-size: var(--font-large);
    align-items: center;
    margin: 4px 0 8px;
    padding-left: 0;
    list-style: none;
  }
</style>
