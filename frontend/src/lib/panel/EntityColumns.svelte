<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import type { TreeEntity } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import ActionButton from '../ui/ActionButton.svelte'
  import { columnActions } from '../nodeActions'
  import { refName } from '../fieldType'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
  const tables = $derived((node.parent?.children ?? []).filter((c) => c.kind === 'entity').map((c) => refName((c.data as TreeEntity).name, c.id)))
</script>

<ColumnTable attributes={data.attributes} {tables} m2m={data.m2m} section={node.parent} entityId={node.id} tableName={data.name} />
<ListAdd>
  {#each columnActions(node) as action (action.text)}<ActionButton {action} />{/each}
</ListAdd>
