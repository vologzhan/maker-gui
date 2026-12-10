<script lang="ts">
  import NameField from './NameField.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeDto } from '../../api/response/tree'
  import { dto } from '../../api/controller/dto'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import AddButton from '../AddButton.svelte'
  import RemoveButton from '../RemoveButton.svelte'
  import { reportSaveError, saveForm } from '../actions'
  import FieldTable from './FieldTable.svelte'
  import { addField } from './create'
  import { dtoRemoveText } from './fieldRows'

  let {
    dto: d,
    dtoNames,
  }: {
    dto: TreeDto
    /** Имена DTO-типов контроллера: поле может ссылаться на любой из них (FAQ 34). */
    dtoNames: string[]
  } = $props()

  let confirming = $state(false)

  async function remove() {
    confirming = false
    try {
      await saveForm(() => dto.delete({ id: d.id }))
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<div class="dto">
  <div class="head field-row">
    <NameField name={d.name} defaultName={d.default_name} onsave={(name) => saveForm(() => dto.update({ id: d.id, name }))} />
    <div class="actions">
      <RemoveButton kind="dto" onclick={() => (confirming = true)} />
    </div>
  </div>
  <FieldTable part="dto" fields={d.fields} {dtoNames} />
  <ListAdd><AddButton kind="field" onclick={() => addField(d.id, 'dto', '', dtoNames)} /></ListAdd>
</div>

{#if confirming}
  <ConfirmDialog
    title={`Удалить тип «${d.name}»?`}
    text={dtoRemoveText(d.fields.length)}
    confirmLabel="Удалить"
    onconfirm={remove}
    oncancel={() => (confirming = false)}
  />
{/if}

<style>
  .dto {
    border-top: 1px solid #e3e6ec;
    padding: 8px 0 12px;
  }
  .head {
    gap: 12px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 4px;
    flex: none;
  }
</style>
