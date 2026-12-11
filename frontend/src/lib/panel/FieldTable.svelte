<script lang="ts">
  import EditTable from './EditTable.svelte'
  import NameField from './NameField.svelte'
  import type { TreeField } from '../../api/response/tree'
  import { field } from '../../api/controller/field'
  import { saveForm, saveOrReport } from '../actions'
  import { sourceOptions, typeOptions } from '../fieldType'
  import { treeStore } from '../state.svelte'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { ENTITY, FIELD, TEXT, removeLabel } from '../dictionary'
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

<EditTable heads={heads} empty={rows.length === 0} emptyText={ENTITY.field.none}>
    {#each rows as row (row.field.id)}
      {@const f = row.field}
      <tr>
        <td>
          <NameField
            hideLabel
            name={f.name}
            defaultName={f.default_name}
            disabled={row.locks.name}
            missing={f.missing.includes('name')}
            onsave={(name) => save(f, { name })}
          />
          {#if f.error}<span class="error" role="alert">{TEXT.typeUnknownInCode(f.error)}</span>{/if}
        </td>
        <td>
          <Field hideLabel label={FIELD.type} kind="select" options={types} value={f.type} missing={f.missing.includes('type')} onsave={(v) => save(f, { type: v as string })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.array} kind="checkbox" value={f.array} onsave={(v) => save(f, { array: v as boolean })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.optional} kind="checkbox" value={f.optional} onsave={(v) => save(f, { optional: v as boolean })} />
        </td>
        {#if hasSource}
          <td>
            <Field hideLabel label={FIELD.source} kind="select" options={sourceOptions(row.locks.source)} value={f.source} disabled={row.locks.source} missing={f.missing.includes('source')} onsave={(v) => save(f, { source: v as string })} />
          </td>
        {/if}
        <td class="actions">
          {#if row.removable}
            <RemoveConfirm label={removeLabel('field')} dialog={fieldRemoveDialog(f.name)} onremove={() => saveOrReport(() => field.delete({ id: f.id }))} />
          {/if}
        </td>
      </tr>
    {/each}
</EditTable>


<style>
  .error {
    display: block;
    color: var(--danger);
  }
</style>
