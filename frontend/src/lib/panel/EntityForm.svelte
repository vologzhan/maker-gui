<script lang="ts">
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import Field from './Field.svelte'
  import PanelHeader from './PanelHeader.svelte'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
</script>

<div>
  <PanelHeader {node} heading="Таблица" />
  <Field
    label="Имя таблицы"
    value={nameInput(data.default_name, data.name)}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => entity.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <h3>Колонки</h3>
  <ColumnTable entityId={node.id} attributes={data.attributes} />
</div>
