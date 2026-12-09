<script lang="ts">
  import { deleteNode, panelItems, reportSaveError, runCreate, type CreateItem } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'

  let { node }: { node: TreeNode } = $props()

  const items = $derived(panelItems(node))
  const creates = $derived(items.filter((i): i is CreateItem => i.op === 'create'))
  const children = $derived(items.flatMap((i) => (i.op === 'delete' ? [i.node] : [])))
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

{#each creates as item (item.label)}
  <button onclick={() => runCreate(item)}>{item.label}</button>
{/each}
{#if children.length === 0}
  <p class="hint">Пока пусто.</p>
{:else}
  <ul>
    {#each children as child (child.key)}
      <li>
        <button class="link" onclick={() => treeStore.select(child)}>{child.name}</button>
        <button class="del" onclick={() => (target = child)}>Удалить</button>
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
  .del {
    font-size: 12px;
  }
</style>
