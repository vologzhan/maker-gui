<script lang="ts">
  import EditTable from './EditTable.svelte'
  import type { TreeAttribute } from '../../api/response/tree'
  import { attribute } from '../../api/controller/attribute'
  import { saveForm, saveOrReport } from '../actions'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { ENTITY, FIELD, removeLabel } from '../dictionary'
  import { columnRemoveDialog } from '../removeDialog'
  import { treeStore } from '../state.svelte'
  import Field from './Field.svelte'
  import TextButton from './TextButton.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import { tableTarget } from './goTo'
  import type { TreeNode } from '../tree'
  import { typeDefault } from './columnDefault'
  import { canRemove, columnNameEdit, columnNameInput, columnRows, fkTableOptions, rowInactive, rowTypeLabel, rowTypeOptions, typeLocked, uniqueByKey } from './columnRows'
  import { attributeUpdate, type AttributeChange } from './requests'
  import { namePlaceholder } from '../names'

  let {
    attributes,
    tables = [],
    m2m = false,
    section = null,
  }: { attributes: TreeAttribute[]; tables?: string[]; m2m?: boolean; section?: TreeNode | null } = $props()

  const rows = $derived(columnRows(attributes, m2m))

  function save(a: TreeAttribute, change: AttributeChange) {
    return saveForm(() => attribute.update(attributeUpdate(a, change)))
  }

</script>

<EditTable heads={[FIELD.name, FIELD.type, FIELD.fkTable, FIELD.length, FIELD.unique, FIELD.nullable, FIELD.default, '']} empty={rows.length === 0} emptyText={ENTITY.column.none}>
    {#each rows as row (row.attribute.id)}
      {@const a = row.attribute}
      {@const suggested = typeDefault(a.type, a.nullable)}
      <tr>
        <td>
          <Field
            hideLabel
            label={FIELD.name}
            value={columnNameInput(a)}
            placeholder={namePlaceholder(a.default_name, a.name_db)}
            missing={a.missing.includes('name_db')}
            disabled={rowInactive(row)}
            onsave={(v) => (columnNameEdit(a, v as string) ? save(a, { name_db: v as string }) : Promise.resolve())}
          />
          {#if a.error}<span class="error" role="alert">Тип в файле не распознан: {a.error}</span>{/if}
        </td>
        <td class="type">
          <Field hideLabel label={FIELD.type} kind="select" options={rowTypeOptions(row, treeStore.columnTypes)} optionLabel={rowTypeLabel(row)} value={a.type} missing={a.missing.includes('type')} disabled={typeLocked(row) || rowInactive(row)} onsave={(v) => save(a, { type: v as string })} />
        </td>
        {#if row.isFk}
          <td>
            <GoToField target={tableTarget(section, a.fk_table)}>
              <Field
                hideLabel
                label={FIELD.fkTable}
                kind="select"
                options={fkTableOptions(tables, a.fk_table)}
                value={a.fk_table}
                missing={a.missing.includes('fk_table')}
                onsave={(v) => save(a, { fk_table: v as string })}
              />
            </GoToField>
          </td>
        {:else}
          <td></td>
        {/if}
        <td>
          {#if row.showLength}
            <Field hideLabel label={FIELD.length} value={String(a.length)} disabled={rowInactive(row)} onsave={(v) => save(a, { length: Number(v) || 0 })} />
          {/if}
        </td>
        <td>
          <Field hideLabel label={FIELD.unique} kind="checkbox" value={uniqueByKey(row) || a.unique} disabled={uniqueByKey(row) || rowInactive(row)} onsave={(v) => save(a, { unique: v as boolean })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.nullable} kind="checkbox" value={a.nullable} disabled={row.isPk || rowInactive(row)} onsave={(v) => save(a, { nullable: v as boolean })} />
        </td>
        <td class="default">
          <div class="default-cell">
            <Field hideLabel label={FIELD.default} value={a.default} disabled={row.isPk || rowInactive(row)} onsave={(v) => save(a, { default: v as string })} />
            <TextButton
              text="auto"
              label="Default auto"
              title={suggested === '' ? 'У типа нет значения по умолчанию' : `Значение по умолчанию: ${suggested}`}
              disabled={row.isPk || rowInactive(row) || suggested === '' || suggested === a.default}
              onclick={() => save(a, { default: suggested })}
            />
          </div>
        </td>
        <td class="actions">
          {#if row.isPkToggle}
            <TextButton
              tone={a.primary_key ? 'danger' : 'add'}
              text={a.primary_key ? 'disable' : 'enable'}
              label={a.primary_key ? 'Выключить PK' : 'Включить PK'}
              title={a.primary_key ? 'Выключить PK: ключ — две связующие колонки' : 'Включить PK'}
              onclick={() => save(a, { primary_key: !a.primary_key })}
            />
          {:else if canRemove(row)}
            <RemoveConfirm label={removeLabel('column')} dialog={columnRemoveDialog(a.name_db)} onremove={() => saveOrReport(() => attribute.delete({ id: a.id }))} />
          {/if}
        </td>
      </tr>
    {/each}
</EditTable>


<style>
  td :global(input[type='text']),
  td :global(select) {
    width: var(--input-width);
    max-width: var(--input-width);
  }
  td.type :global(select) {
    width: var(--input-width-narrow);
    max-width: var(--input-width-narrow);
  }
  td.default :global(input[type='text']) {
    width: var(--input-width-wide);
    max-width: var(--input-width-wide);
  }
  .default-cell {
    display: flex;
    align-items: center;
    gap: 4px;
    width: max-content;
  }
  .default-cell > :global(*) {
    flex: none;
  }
  .error {
    display: block;
    color: var(--danger);
  }
</style>
