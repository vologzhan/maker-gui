<script lang="ts">
  import ActionButton from '../ui/ActionButton.svelte'
  import { fieldAction } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import FieldTable from './FieldTable.svelte'
  import ListAdd from './ListAdd.svelte'

  let { node }: { node: TreeNode } = $props()
</script>

<FieldTable {node} />
<ListAdd><ActionButton action={fieldAction(node)} /></ListAdd>
