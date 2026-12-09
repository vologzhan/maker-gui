<script lang="ts">
  import { panelCreate } from '../actions'
  import RemoveButton from '../RemoveButton.svelte'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import EndpointList from './EndpointList.svelte'
  import CreateButton from './CreateButton.svelte'
  import ListRow from './ListRow.svelte'
  import RemoveConfirm from './RemoveConfirm.svelte'
  import { groupRows } from './controllerRows'

  /** Узел раздела «Контроллеры». */
  let { node }: { node: TreeNode } = $props()

  const groups = $derived(groupRows(node))
  let target = $state.raw<TreeNode | null>(null)
</script>

{#if groups.length === 0}
  <p class="hint">Пока пусто.</p>
{:else}
  <ul class="groups">
    {#each groups as group (group.node.key)}
      {@const endpointCreate = panelCreate(group.node)}
      <li>
        <ListRow>
          {#snippet content()}
            <div class="head">
              <button class="link" onclick={() => treeStore.select(group.node)}>{group.name}</button>
              <span class="path">{group.path}</span>
            </div>
          {/snippet}
          {#snippet actions()}
            <CreateButton action={endpointCreate} />
            <RemoveButton kind="controller" onclick={() => (target = group.node)} />
          {/snippet}
        </ListRow>
        <EndpointList group={group.node} />
      </li>
    {/each}
  </ul>
{/if}

{#if target}
  <RemoveConfirm node={target} oncancel={() => (target = null)} />
{/if}

<style>
  .groups {
    padding-left: 0;
    list-style: none;
  }
  .head {
    display: flex;
    gap: 8px;
    align-items: baseline;
  }
  .path {
    color: var(--muted);
    font-size: 13px;
  }
</style>
