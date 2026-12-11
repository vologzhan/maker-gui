<script lang="ts">
  import ActionButton from '../ui/ActionButton.svelte'
  import { composeActions } from '../nodeActions'
  import type { TreeNode } from '../tree'

  let { node }: { node: TreeNode } = $props()
</script>

<div class="compose-actions">
  {#each composeActions(node) as action (action.text)}<ActionButton {action} />{/each}
</div>

<style>
  .compose-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin: 4px 0 8px;
  }
</style>
