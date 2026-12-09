<script lang="ts">
  import { panelItems, runCreate, type CreateItem } from '../actions'
  import type { TreeNode } from '../tree'
  import { endpointRows } from './controllerRows'
  import RemoveConfirm from './RemoveConfirm.svelte'

  let { group }: { group: TreeNode } = $props()

  const rows = $derived(endpointRows(group))
  const creates = $derived(panelItems(group).filter((i): i is CreateItem => i.op === 'create'))
  let target = $state.raw<TreeNode | null>(null)
</script>

<ul class="endpoints">
  {#each rows as row (row.node.key)}
    <li>
      <span>{`${row.name} · ${row.method} · ${row.path}`}</span>
      <button class="del" onclick={() => (target = row.node)}>Удалить</button>
    </li>
  {/each}
</ul>
{#each creates as item (item.label)}
  <button onclick={() => runCreate(item)}>{item.label}</button>
{/each}

{#if target}
  <RemoveConfirm node={target} oncancel={() => (target = null)} />
{/if}

<style>
  .endpoints {
    margin: 4px 0 8px;
    padding-left: 18px;
    font-size: 13px;
  }
  .del {
    font-size: 12px;
  }
</style>
