<script lang="ts">
  import type { TreeDto } from '../../api/response/tree'
  import { dto } from '../../api/controller/dto'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import { reportSaveError, saveForm } from '../actions'
  import Field from './Field.svelte'
  import FieldTable from './FieldTable.svelte'
  import { dtoRemoveText } from './fieldRows'
  import { hasNameEdit, nameInput } from '../names'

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
  <div class="head">
    <Field
      label="Имя"
      value={nameInput(d.default_name, d.name)}
      onsave={(v) => (hasNameEdit(d.default_name, v as string) ? saveForm(() => dto.update({ id: d.id, name: v as string })) : Promise.resolve())}
    />
    <button onclick={() => (confirming = true)}>Удалить тип</button>
  </div>
  <FieldTable part="dto" parentId={d.id} fields={d.fields} {dtoNames} />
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
    display: flex;
    align-items: flex-end;
    gap: 12px;
  }
</style>
