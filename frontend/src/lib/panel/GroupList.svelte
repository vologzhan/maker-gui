<script lang="ts">
  import { panelItems, runCreate, type CreateItem } from '../actions'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import EndpointList from './EndpointList.svelte'
  import RemoveConfirm from './RemoveConfirm.svelte'
  import { groupRows } from './controllerRows'

  /** Узел раздела «Группы контроллеров». */
  let { node }: { node: TreeNode } = $props()

  const groups = $derived(groupRows(node))
  const creates = $derived(panelItems(node).filter((i): i is CreateItem => i.op === 'create'))
  let target = $state.raw<TreeNode | null>(null)
</script>

{#each creates as item (item.label)}
  <button onclick={() => runCreate(item)}>{item.label}</button>
{/each}
{#if groups.length === 0}
  <p class="hint">Пока пусто.</p>
{:else}
  <ul class="groups">
    {#each groups as group (group.node.key)}
      <li>
        <div class="head">
          <button class="link" onclick={() => treeStore.select(group.node)}>{group.name}</button>
          <span class="path">{group.path}</span>
          <button class="del" onclick={() => (target = group.node)}>Удалить</button>
        </div>
        <EndpointList group={group.node} />
      </li>
    {/each}
  </ul>
{/if}

{#if target}
  <RemoveConfirm node={target} oncancel={() => (target = null)} />
{/if}

<style>
  .hint {
    color: #7a8294;
  }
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
    color: #7a8294;
    font-size: 13px;
  }
  .link {
    border: none;
    background: none;
    padding: 2px 0;
    font: inherit;
    color: var(--accent, #4a7bd0);
    cursor: pointer;
  }
  .del {
    font-size: 12px;
  }
</style>
