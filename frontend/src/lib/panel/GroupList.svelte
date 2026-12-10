<script lang="ts">
  import { panelCreate } from '../actions'
  import type { TreeNode } from '../tree'
  import EndpointList from './EndpointList.svelte'
  import CreateButton from './CreateButton.svelte'
  import ListRow from './ListRow.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import RowGrid from './RowGrid.svelte'
  import { groupRows } from './controllerRows'

  /**
   * Узел раздела «Контроллеры»: одна сетка на страницу (FAQ 11) — имя, метод, путь, кнопки.
   * У контроллера колонка метода пустая, его путь — в колонке пути; ниже — его endpoint с отступом.
   */
  let { node }: { node: TreeNode } = $props()

  const groups = $derived(groupRows(node))
</script>

<RowGrid columns={4} empty={groups.length === 0}>
  {#each groups as group (group.node.key)}
    {@const endpointCreate = panelCreate(group.node)}
    <ListRow node={group.node}>
      {#snippet cells()}
        <span class="cell"></span>
        <span class="cell path">{group.path}</span>
      {/snippet}
      {#snippet actions()}
        <!-- корзина первой: корзины контроллеров и endpoint стоят в один ряд (FAQ 21) -->
        <RemoveNodeButton node={group.node} />
        <CreateButton action={endpointCreate} />
      {/snippet}
    </ListRow>
    <EndpointList group={group.node} nested />
  {/each}
</RowGrid>

<style>
  .path {
    color: var(--muted);
    font-size: 13px;
  }
</style>
