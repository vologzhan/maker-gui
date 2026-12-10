<script lang="ts">
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import RelationTable from './RelationTable.svelte'
  import Field from './Field.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import AddButton from '../AddButton.svelte'
  import { addColumn } from './create'
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
  /** Все таблицы сервиса — варианты FK-таблицы (TASK). */
  const tables = $derived((node.parent?.children ?? []).filter((c) => c.kind === 'entity').map((c) => (c.data as TreeEntity).name))
</script>

<div>
  <PageHeader {node} />
  <Field
    label="Имя"
    value={nameInput(data.default_name, data.name)}
    placeholder={namePlaceholder(data.default_name, data.name)}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => entity.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <SectionHeader level="h3" heading="Колонки">
    {#snippet actions()}
      <AddButton kind="column" onclick={() => addColumn(node.id)} />
    {/snippet}
  </SectionHeader>
  <ColumnTable attributes={data.attributes} {tables} m2m={data.m2m} />
  <SectionHeader level="h3" heading="Связи" />
  <RelationTable relations={data.relations} />
</div>
