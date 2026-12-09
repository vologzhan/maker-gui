<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RemoveConfirm from './RemoveConfirm.svelte'
  import { endpointRows } from './controllerRows'

  let { group }: { group: TreeNode } = $props()

  const rows = $derived(endpointRows(group))
  let target = $state.raw<TreeNode | null>(null)
</script>

<ul class="endpoints">
  {#each rows as row (row.node.key)}
    <li>
      <ListRow>
        {#snippet content()}
          <span>{`${row.name} · ${row.method} · ${row.path}`}</span>
        {/snippet}
        {#snippet actions()}
          <IconButton icon={icons.trash} label="Удалить" danger onclick={() => (target = row.node)} />
        {/snippet}
      </ListRow>
    </li>
  {/each}
</ul>

{#if target}
  <RemoveConfirm node={target} oncancel={() => (target = null)} />
{/if}

<style>
  .endpoints {
    margin: 4px 0 8px;
    padding-left: 18px;
    font-size: 13px;
  }
</style>
