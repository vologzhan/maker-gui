<script lang="ts">
  import { removeDialog } from '../removeDialog'
  import { countRemoved, type TreeNode } from '../tree'
  import RemoveConfirm from './RemoveConfirm.svelte'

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

<h2>{heading}</h2>
{#if deletable}
  <div class="remove">
    <button onclick={() => (confirming = true)}>{dialog.label}</button>
  </div>
{/if}

{#if confirming}
  <RemoveConfirm {node} oncancel={() => (confirming = false)} />
{/if}
