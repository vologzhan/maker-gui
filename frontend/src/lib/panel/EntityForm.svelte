<script lang="ts">
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
</script>

<div>
  <h2>Таблица</h2>
  <Field
    label="Имя таблицы"
    value={data.name}
    onsave={(v) => saveForm(() => entity.update({ id: node.id, name: v as string }))}
  />
</div>
