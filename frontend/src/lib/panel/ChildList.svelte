<script lang="ts">
  import { deleteNode, reportSaveError } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'

  let { node }: { node: TreeNode } = $props()

  const children = $derived(node.children)
  let target = $state.raw<TreeNode | null>(null)

  async function remove() {
    const victim = target
    target = null
    if (!victim) return
    try {
      await deleteNode(victim)
    } catch (error) {
      reportSaveError(error)
    }
  }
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
            <IconButton icon={icons.trash} label="Удалить" danger onclick={() => (target = child)} />
          {/snippet}
        </ListRow>
      </li>
    {/each}
  </ul>
{/if}

{#if target}
  <ConfirmDialog
    title={`Удалить «${target.name}»?`}
    text="Элемент будет удалён."
    confirmLabel="Удалить"
    onconfirm={remove}
    oncancel={() => (target = null)}
  />
{/if}

<style>
  ul {
    padding-left: 0;
    list-style: none;
  }
</style>
