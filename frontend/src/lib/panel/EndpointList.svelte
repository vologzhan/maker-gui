<script lang="ts">
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { endpointRows } from './controllerRows'
  import { methodColor } from './methodColor'

  /**
   * Строки endpoint группы: имя, метод, путь, кнопки (FAQ 7). Без контейнера — их вкладывают в RowGrid из 4 колонок.
   * nested — отступ имени под строкой контроллера на странице «Контроллеры».
   * removing — подсветка удаления: курсор на корзине контроллера, endpoint удалятся вместе с ним.
   */
  let { group, nested = false, removing = false }: { group: TreeNode; nested?: boolean; removing?: boolean } = $props()

  const rows = $derived(endpointRows(group))
</script>

{#each rows as row (row.node.key)}
  <ListRow node={row.node} {nested} {removing}>
    {#snippet cells()}
      <span class="cell method" style:color={methodColor(row.method)}>{row.method}</span>
      <span class="cell path">{row.path}</span>
    {/snippet}
    {#snippet actions()}
      <RemoveNodeButton node={row.node} />
    {/snippet}
  </ListRow>
{/each}

<style>
  .method {
    font-size: var(--font-small);
    font-weight: 600;
  }
  .path {
    color: var(--muted);
    font-size: var(--font-base);
  }
</style>
