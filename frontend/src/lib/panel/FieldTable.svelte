<script lang="ts">
  import Message from '../ui/Message.svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import EditTable from './EditTable.svelte'
  import NameField from './NameField.svelte'
  import type { TreeField } from '../../api/response/tree'
  import { errorMessage } from '../tree'
  import { field } from '../../api/controller/field'
  import { removePlain, saveForm, saveOrReport } from '../actions'
  import { sourceOptions, typeOptions } from '../fieldType'
  import { treeStore } from '../state.svelte'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { FIELD, TEXT, removeLabel, noneLabel } from '../dictionary'
  import { fieldRemoveDialog } from '../removeDialog'
  import Field from './Field.svelte'
  import { fieldRows, type TablePart } from './fieldRows'
  import { fieldUpdate, type FieldChange } from './requests'

  let {
    part,
    fields,
    dtoNames,
  }: {
    part: TablePart
    fields: TreeField[]
    dtoNames: string[]
  } = $props()

  const rows = $derived(fieldRows(fields, part))
  const types = $derived(typeOptions(treeStore.fieldTypes, dtoNames))
  const hasSource = $derived(part === 'request')

  function save(f: TreeField, change: FieldChange) {
    return saveForm(() => field.update(fieldUpdate(f, change)))
  }

  const heads = $derived([FIELD.name, FIELD.type, FIELD.array, FIELD.optional, ...(hasSource ? [FIELD.source] : []), ''])
</script>

<EditTable heads={heads} widths={['', '', 'var(--col-check)', 'var(--col-check)', ...(hasSource ? ['var(--col-source)'] : []), 'var(--col-action)']} minWidth="31rem" empty={rows.length === 0} emptyText={noneLabel('field')}>
    {#each rows as row (row.field.id)}
      {@const f = row.field}
      <tr data-row={f.id}>
        <td>
          <NameField
            hideLabel
            name={f.name}
            disabled={row.locks.name}
            message={fieldMessage(f.errors, 'name')}
            onsave={(name) => save(f, { name })}
          />
          {#if !f.draft && errorMessage(f.errors, 'type')}<Message text={TEXT.typeUnknownInCode(errorMessage(f.errors, 'type'))} />{/if}
        </td>
        <td>
          <Field hideLabel label={FIELD.type} kind="select" options={types} value={f.type} message={fieldMessage(f.errors, 'type')} onsave={(v) => save(f, { type: v as string })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.array} kind="checkbox" value={f.array} onsave={(v) => save(f, { array: v as boolean })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.optional} kind="checkbox" value={f.optional} onsave={(v) => save(f, { optional: v as boolean })} />
        </td>
        {#if hasSource}
          <td>
            <Field hideLabel label={FIELD.source} kind="select" options={sourceOptions(row.locks.source)} value={f.source} disabled={row.locks.source} message={fieldMessage(f.errors, 'source')} onsave={(v) => save(f, { source: v as string })} />
          </td>
        {/if}
        <td class="actions">
          {#if row.removable}
            <RemoveConfirm label={removeLabel('field')} onclick={() => void removePlain(f.id, fieldRemoveDialog(f), () => field.delete({ id: f.id }))} />
          {/if}
        </td>
      </tr>
    {/each}
</EditTable>
