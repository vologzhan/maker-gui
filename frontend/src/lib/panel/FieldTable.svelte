<script lang="ts">
  import type { TreeField } from '../../api/response/tree'
  import { field } from '../../api/controller/field'
  import { reportSaveError, saveForm } from '../actions'
  import { sourceOptions, typeOptions } from '../fieldType'
  import { treeStore } from '../state.svelte'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import RemoveButton from '../RemoveButton.svelte'
  import Field from './Field.svelte'
  import { fieldRows, type TablePart } from './fieldRows'
  import { fieldUpdate, type FieldChange } from './requests'
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'

  let {
    part,
    fields,
    dtoNames,
  }: {
    part: TablePart
    fields: TreeField[]
    /** Имена DTO-типов контроллера для списка типов. */
    dtoNames: string[]
  } = $props()

  const rows = $derived(fieldRows(fields, part))
  const types = $derived(typeOptions(treeStore.fieldTypes, dtoNames))
  const hasSource = $derived(part === 'request')

  let confirm = $state<TreeField | null>(null)

  function save(f: TreeField, change: FieldChange) {
    return saveForm(() => field.update(fieldUpdate(f, change)))
  }

  async function remove(f: TreeField) {
    confirm = null
    try {
      await saveForm(() => field.delete({ id: f.id }))
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<div class="table">
  <table>
    <thead>
      <tr>
        <th>Имя</th>
        <th>Тип</th>
        <th>Массив</th>
        <th>Необязательное</th>
        {#if hasSource}<th>Источник</th>{/if}
        <th></th>
      </tr>
    </thead>
    <tbody>
      {#each rows as row (row.field.id)}
        {@const f = row.field}
        <tr>
          <td>
            <Field
              hideLabel
              label="Имя"
              value={nameInput(f.default_name, f.name)}
              placeholder={namePlaceholder(f.default_name, f.name)}
              disabled={row.locks.name}
              missing={f.missing.includes('name')}
              onsave={(v) => (hasNameEdit(f.default_name, v as string) ? save(f, { name: v as string }) : Promise.resolve())}
            />
            {#if f.error}<span class="error" role="alert">Тип в коде не распознан: {f.error}</span>{/if}
          </td>
          <td>
            <Field hideLabel label="Тип" kind="select" options={types} value={f.type} missing={f.missing.includes('type')} onsave={(v) => save(f, { type: v as string })} />
          </td>
          <td>
            <Field hideLabel label="Массив" kind="checkbox" value={f.array} onsave={(v) => save(f, { array: v as boolean })} />
          </td>
          <td>
            <Field hideLabel label="Необязательное" kind="checkbox" value={f.optional} onsave={(v) => save(f, { optional: v as boolean })} />
          </td>
          {#if hasSource}
            <td>
              <Field hideLabel label="Источник" kind="select" options={sourceOptions(row.locks.source)} value={f.source} disabled={row.locks.source} missing={f.missing.includes('source')} onsave={(v) => save(f, { source: v as string })} />
            </td>
          {/if}
          <td class="actions">
            {#if row.removable}
              <RemoveButton kind="field" onclick={() => (confirm = f)} />
            {/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
  {#if rows.length === 0}<p class="hint">Полей пока нет.</p>{/if}
</div>

{#if confirm}
  {@const target = confirm}
  <ConfirmDialog
    title={`Удалить поле «${target.name}»?`}
    text="Поле будет удалено."
    confirmLabel="Удалить"
    onconfirm={() => remove(target)}
    oncancel={() => (confirm = null)}
  />
{/if}

<style>
  table {
    border-collapse: collapse;
    font-size: 13px;
  }
  th {
    text-align: left;
    color: #4a5263;
    font-weight: 500;
    padding: 4px 8px 4px 0;
  }
  td {
    vertical-align: middle;
    padding: 4px 8px 4px 0;
  }
  td :global(.field) {
    margin-bottom: 0;
  }
  td.actions {
    vertical-align: middle;
  }
  .error {
    display: block;
    color: var(--danger);
  }
</style>
