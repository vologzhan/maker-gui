<script lang="ts">
  import type { TreeNode } from '../tree'
  import ChildList from './ChildList.svelte'

  let { node }: { node: TreeNode } = $props()
</script>

<div class="section">
  <h2>{node.name}</h2>
  <ChildList {node} />
</div>

<style>
  .section {
    font-size: 14px;
  }
</style>
