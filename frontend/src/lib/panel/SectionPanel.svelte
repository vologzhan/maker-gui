<script lang="ts">
  import type { TreeNode } from '../tree'
  import { menuItems, runCreate, type CreateItem } from '../actions'
  import { treeStore } from '../state.svelte'

  let { node }: { node: TreeNode } = $props()

  const creates = $derived(
    menuItems(node, []).filter((item): item is CreateItem => item.op === 'create'),
  )
</script>

<div class="section">
  <h2>{node.name}</h2>
  {#if creates.length > 0}
    <button onclick={() => runCreate(creates[0])}>Создать</button>
  {/if}
  {#if node.children.length === 0}
    <p class="hint">Пока пусто.</p>
  {:else}
    <ul>
      {#each node.children as child (child.key)}
        <li><button class="link" onclick={() => treeStore.select(child)}>{child.name}</button></li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .section {
    font-size: 14px;
  }
  .hint {
    color: #7a8294;
  }
  .link {
    border: none;
    background: none;
    padding: 2px 0;
    font: inherit;
    color: var(--accent, #4a7bd0);
    cursor: pointer;
  }
</style>
