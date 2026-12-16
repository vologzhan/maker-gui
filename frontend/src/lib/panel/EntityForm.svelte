<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import NameField from './NameField.svelte'
  import type { TreeEntity } from '../../api/response/tree'
  import { renameEntity, saveForm } from '../actions'
  import { tableUsages, type TreeNode } from '../tree'
  import { treeStore } from '../state.svelte'
  import UsedBy from './UsedBy.svelte'
  import PageHeader from './PageHeader.svelte'
  import M2mRow from './M2mRow.svelte'
  import EntityColumns from './EntityColumns.svelte'
  import RelationTable from './RelationTable.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import { ENTITY } from '../dictionary'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeEntity)
  const usages = $derived(tableUsages(treeStore.roots, node))
</script>

<div>
  <PageHeader {node} />
  <NameField name={data.name} message={fieldMessage(data.errors, 'name')} review={hasConfirm(data.errors, 'name')} onsave={(name) => saveForm(() => renameEntity(data, name))} />
  <M2mRow data={data} section={node.parent} />
  <SectionHeader level="h3" heading={ENTITY.column.many} />
  <EntityColumns {node} />
  <SectionHeader level="h3" heading={ENTITY.relation.many} />
  <RelationTable relations={data.relations} section={node.parent} />
  <UsedBy {usages} />
</div>
