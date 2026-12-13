<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import type { TreeNode } from '../tree'
  import DtoItemName from './DtoItemName.svelte'
  import FileDtos from './FileDtos.svelte'
  import PageHeader from './PageHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))
</script>

<div>
  <PageHeader {node} />
  <DtoItemName {node} />
  <FileDtos {node} />
</div>
