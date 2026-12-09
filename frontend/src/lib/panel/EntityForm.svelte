<script lang="ts">
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { deleteNode, reportSaveError, saveForm } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import type { TreeNode } from '../tree'
  import ColumnTable from './ColumnTable.svelte'
  import Field from './Field.svelte'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeEntity)
  let confirm = $state(false)

  async function remove() {
    confirm = false
    try {
      await deleteNode(node)
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<div>
  <h2>Таблица</h2>
  <Field
    label="Имя таблицы"
    value={nameInput(data.default_name, data.name)}
    onsave={(v) => (hasNameEdit(data.default_name, v as string) ? saveForm(() => entity.update({ id: node.id, name: v as string })) : Promise.resolve())}
  />
  <h3>Колонки</h3>
  <ColumnTable entityId={node.id} attributes={data.attributes} />
  <button onclick={() => (confirm = true)}>Удалить таблицу</button>
</div>

{#if confirm}
  <ConfirmDialog
    title={`Удалить таблицу «${data.name}»?`}
    text="Таблица и её колонки будут удалены."
    confirmLabel="Удалить"
    onconfirm={remove}
    oncancel={() => (confirm = false)}
  />
{/if}
