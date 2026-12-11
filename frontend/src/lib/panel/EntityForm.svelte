<script lang="ts">
  import Field from './Field.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import RelationTable from './RelationTable.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import AddButton from '../AddButton.svelte'
  import { hasColumn, timestampColumns } from './columnRows'
  import { addColumn, addTimestampColumn } from './create'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
  /** Все таблицы сервиса — варианты FK-таблицы (TASK). */
  const tables = $derived((node.parent?.children ?? []).filter((c) => c.kind === 'entity').map((c) => (c.data as TreeEntity).name))
</script>

<div>
  <PageHeader {node} />
  <Field label="Имя" value={data.name} required onsave={(name) => saveForm(() => entity.update({ id: node.id, name: name as string }))} />
  <SectionHeader level="h3" heading="Колонки" />
  <ColumnTable attributes={data.attributes} {tables} m2m={data.m2m} section={node.parent} />
  <ListAdd>
    <AddButton kind="column" onclick={() => addColumn(node.id)} />
    <!-- кнопки колонок времени, которых ещё нет в таблице: добавленная колонка свою кнопку скрывает -->
    {#each timestampColumns.filter((c) => !hasColumn(data.attributes, c.name)) as column (column.name)}
      <AddButton
        kind="column"
        text={column.name}
        label={`Добавить колонку ${column.name}`}
        onclick={() => addTimestampColumn(node.id, column)}
      />
    {/each}
  </ListAdd>
  <SectionHeader level="h3" heading="Связи" />
  <RelationTable relations={data.relations} section={node.parent} />
</div>
