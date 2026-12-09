<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'
  import { removeDialog } from '../removeDialog'
  import { countRemoved, type TreeNode } from '../tree'
  import RemoveConfirm from './RemoveConfirm.svelte'

  /** Заголовок страницы: имя слева, корзина удаления справа в той же строке (FAQ 4, 6, 8). */
  let {
    node,
    heading,
    deletable = true,
  }: {
    node: TreeNode
    heading: string
    /** У фиксированного сервиса кнопки нет (FAQ 8). */
    deletable?: boolean
  } = $props()

  let confirming = $state(false)
  const dialog = $derived(removeDialog(node, countRemoved(node)))
</script>

<div class="page-header">
  <h2>{heading}</h2>
  {#if deletable}
    <IconButton icon={icons.trash} label={dialog.label} danger onclick={() => (confirming = true)} />
  {/if}
</div>

{#if confirming}
  <RemoveConfirm {node} oncancel={() => (confirming = false)} />
{/if}

<style>
  .page-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
</style>
