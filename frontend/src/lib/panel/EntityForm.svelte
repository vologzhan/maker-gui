<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import Field from './Field.svelte'
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import PageHeader from './PageHeader.svelte'
  import M2mRow from './M2mRow.svelte'
  import EntityColumns from './EntityColumns.svelte'
  import RelationTable from './RelationTable.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import { ENTITY, FIELD } from '../dictionary'
  import { entityUpdate } from './requests'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const data = $derived(node.data as TreeEntity)
</script>

<div>
  <PageHeader {node} />
  <Field label={FIELD.name} value={data.name} message={fieldMessage(data.errors, 'name')} onsave={(name) => saveForm(() => entity.update(entityUpdate(data, { name: name as string })))} />
  <M2mRow data={data} section={node.parent} />
  <SectionHeader level="h3" heading={ENTITY.column.many} />
  <EntityColumns {node} />
  <SectionHeader level="h3" heading={ENTITY.relation.many} />
  <RelationTable relations={data.relations} section={node.parent} />
</div>
