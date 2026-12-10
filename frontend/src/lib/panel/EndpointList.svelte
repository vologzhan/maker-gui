<script lang="ts">
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { endpointRows } from './controllerRows'

  /**
   * Строки endpoint группы: имя, метод, путь, кнопки (FAQ 7). Без контейнера — их вкладывают в RowGrid из 4 колонок.
   * nested — отступ имени под строкой контроллера на странице «Контроллеры».
   */
  let { group, nested = false }: { group: TreeNode; nested?: boolean } = $props()

  const rows = $derived(endpointRows(group))
</script>

{#each rows as row (row.node.key)}
  <ListRow node={row.node} {nested}>
    {#snippet cells()}
      <span class="cell method">{row.method}</span>
      <span class="cell path">{row.path}</span>
    {/snippet}
    {#snippet actions()}
      <RemoveNodeButton node={row.node} />
    {/snippet}
  </ListRow>
{/each}

<style>
  .method {
    font-size: 12px;
    font-weight: 600;
    color: var(--label);
  }
  .path {
    color: var(--muted);
    font-size: 13px;
  }
</style>
