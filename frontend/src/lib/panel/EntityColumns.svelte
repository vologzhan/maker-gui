<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import type { TreeEntity } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import ActionButton from '../ui/ActionButton.svelte'
  import { columnActions } from '../nodeActions'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
  const tables = $derived((node.parent?.children ?? []).filter((c) => c.kind === 'entity').map((c) => (c.data as TreeEntity).name))
</script>

<ColumnTable attributes={data.attributes} {tables} m2m={data.m2m} section={node.parent} />
<ListAdd>
  {#each columnActions(node) as action (action.text)}<ActionButton {action} />{/each}
</ListAdd>
