<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import type { TreeEntity } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import AddButton from '../ui/AddButton.svelte'
  import { addProps } from '../dictionary'
  import { hasColumn, timestampColumns } from './columnRows'
  import { addColumn, addTimestampColumn } from './create'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
  const tables = $derived((node.parent?.children ?? []).filter((c) => c.kind === 'entity').map((c) => (c.data as TreeEntity).name))
</script>

<ColumnTable attributes={data.attributes} {tables} m2m={data.m2m} section={node.parent} />
<ListAdd>
  <AddButton {...addProps('column')} onclick={() => addColumn(node.id)} />
  {#each timestampColumns.filter((c) => !hasColumn(data.attributes, c.name)) as column (column.name)}
    <AddButton
      {...addProps('column', column.name)}
      onclick={() => addTimestampColumn(node.id, column)}
    />
  {/each}
</ListAdd>
