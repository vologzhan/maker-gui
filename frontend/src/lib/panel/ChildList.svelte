<script lang="ts">
  import RemoveButton from '../RemoveButton.svelte'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RemoveConfirm from './RemoveConfirm.svelte'

  let { node }: { node: TreeNode } = $props()

  const children = $derived(node.children)
  let target = $state.raw<TreeNode | null>(null)
</script>

{#if children.length === 0}
  <p class="hint">Пока пусто.</p>
{:else}
  <ul>
    {#each children as child (child.key)}
      <li>
        <ListRow>
          {#snippet content()}
            <button class="link" onclick={() => treeStore.select(child)}>{child.name}</button>
          {/snippet}
          {#snippet actions()}
            <RemoveButton kind="entity" onclick={() => (target = child)} />
          {/snippet}
        </ListRow>
      </li>
    {/each}
  </ul>
{/if}

{#if target}
  <RemoveConfirm node={target} oncancel={() => (target = null)} />
{/if}

<style>
  ul {
    padding-left: 0;
    list-style: none;
  }
</style>
