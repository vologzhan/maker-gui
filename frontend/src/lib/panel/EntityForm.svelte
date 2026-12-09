<script lang="ts">
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import Field from './Field.svelte'
  import PageHeader from './PageHeader.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'
  import { addColumn } from './create'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
</script>

<div>
  <PageHeader {node} heading="Таблица" />
  <Field
    label="Имя таблицы"
    value={nameInput(data.default_name, data.name)}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => entity.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <SectionHeader level="h3" heading="Колонки">
    {#snippet actions()}
      <IconButton icon={icons.plus} label="Колонка" onclick={() => addColumn(node.id)} />
    {/snippet}
  </SectionHeader>
  <ColumnTable attributes={data.attributes} />
</div>
