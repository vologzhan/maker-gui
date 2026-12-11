<script lang="ts">
  import ListAdd from './ListAdd.svelte'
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

  /** Контроллер, над корзиной которого курсор: его endpoint подсвечиваются как удаляемые. */
  let removingKey = $state<string | null>(null)
</script>

<RowGrid columns={4} empty={groups.length === 0}>
  {#each groups as group (group.node.key)}
    {@const endpointCreate = panelCreate(group.node)}
    <ListRow node={group.node} onremovehover={(on) => (removingKey = on ? group.node.key : null)}>
      {#snippet cells()}
        <span class="cell"></span>
        <span class="cell path">{group.path}</span>
      {/snippet}
      {#snippet actions()}
        <RemoveNodeButton node={group.node} />
      {/snippet}
    </ListRow>
    <EndpointList group={group.node} nested removing={removingKey === group.node.key} />
    {#if endpointCreate}
      <!-- «+ Endpoint» под endpoint контроллера, с отступом вложенных строк -->
      <ListAdd nested><CreateButton action={endpointCreate} /></ListAdd>
    {/if}
  {/each}
</RowGrid>

<style>
  .path {
    color: var(--muted);
    font-size: var(--font-base);
  }
</style>
