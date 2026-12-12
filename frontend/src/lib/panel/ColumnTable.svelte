<script lang="ts">
  import Message from '../ui/Message.svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import EditTable from './EditTable.svelte'
  import type { TreeAttribute } from '../../api/response/tree'
  import { attribute } from '../../api/controller/attribute'
  import { removePlain, saveForm, saveOrReport, writeAttribute } from '../actions'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { FIELD, TEXT, removeLabel, noneLabel } from '../dictionary'
  import { columnRemoveDialog } from '../removeDialog'
  import { treeStore } from '../state.svelte'
  import Field from './Field.svelte'
  import TextButton from './TextButton.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'
  import { tableTarget } from './goTo'
  import { errorMessage, type TreeNode } from '../tree'
  import { typeDefault } from './columnDefault'
  import { canRemove, columnRows, fkNameFollows, fkTableOptions, rowInactive, rowTypeLabel, rowTypeOptions, typeLocked, uniqueByKey } from './columnRows'
  import { type AttributeChange } from './requests'

  let {
    attributes,
    tables = [],
    m2m = false,
    section = null,
    entityId = '',
    tableName = '',
  }: { attributes: TreeAttribute[]; tables?: string[]; m2m?: boolean; section?: TreeNode | null; entityId?: string; tableName?: string } = $props()

  const rows = $derived(columnRows(attributes, m2m))

  const linkColumns = $derived(attributes.filter((a) => a.link).map((a) => a.name_db))

  function save(a: TreeAttribute, change: AttributeChange) {
    return saveForm(() => writeAttribute(tableName, linkColumns, a, change))
  }

  function saveFkTable(a: TreeAttribute, table: string) {
    if (table === '' || !fkNameFollows(a.name_db, a.fk_table, a.fk_column)) return save(a, { fk_table: table })
    return saveOrReport(async () => {
      const { name } = await attribute.name({ entity_id: entityId, id: a.id, fk_table: table })
      await writeAttribute(tableName, linkColumns, a, { fk_table: table, name_db: name })
    })
  }

</script>

<EditTable heads={[FIELD.name, FIELD.type, FIELD.fkTable, FIELD.length, FIELD.unique, FIELD.nullable, FIELD.default, '']} empty={rows.length === 0} emptyText={noneLabel('column')}>
    {#each rows as row (row.attribute.id)}
      {@const a = row.attribute}
      {@const suggested = typeDefault(a.type, a.nullable)}
      <tr>
        <td>
          <Field
            hideLabel
            label={FIELD.name}
            value={a.name_db}
            message={fieldMessage(a.errors, 'name_db')}
            disabled={rowInactive(row)}
            onsave={(v) => save(a, { name_db: v as string })}
          />
          {#if !a.draft && errorMessage(a.errors, 'type')}<Message text={TEXT.typeUnknownInFile(errorMessage(a.errors, 'type'))} />{/if}
        </td>
        <td class="type">
          <Field hideLabel label={FIELD.type} kind="select" options={rowTypeOptions(row, treeStore.columnTypes)} optionLabel={rowTypeLabel(row)} value={a.type} message={fieldMessage(a.errors, 'type')} disabled={typeLocked(row) || rowInactive(row)} onsave={(v) => save(a, { type: v as string })} />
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
                message={fieldMessage(a.errors, 'fk_table')}
                onsave={(v) => saveFkTable(a, v as string)}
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
          <ControlRow>
            <Field hideLabel label={FIELD.default} value={a.default} disabled={row.isPk || rowInactive(row)} onsave={(v) => save(a, { default: v as string })} />
            <ControlSlot><TextButton
              text={TEXT.auto}
              label={TEXT.defaultAuto}
              title={suggested === '' ? TEXT.noDefault : TEXT.defaultValue(suggested)}
              disabled={row.isPk || rowInactive(row) || suggested === '' || suggested === a.default}
              onclick={() => saveOrReport(() => writeAttribute(tableName, linkColumns, a, { default: suggested }))}
            /></ControlSlot>
          </ControlRow>
        </td>
        <td class="actions">
          {#if row.isPkToggle}
            <TextButton
              tone={a.primary_key ? 'danger' : 'add'}
              text={a.primary_key ? TEXT.disable : TEXT.enable}
              label={a.primary_key ? TEXT.disablePk : TEXT.enablePk}
              title={a.primary_key ? TEXT.disablePkTitle : TEXT.enablePk}
              onclick={() => saveOrReport(() => writeAttribute(tableName, linkColumns, a, { primary_key: !a.primary_key }))}
            />
          {:else if canRemove(row)}
            <RemoveConfirm label={removeLabel('column')} onclick={() => void removePlain(a.id, columnRemoveDialog(a.name_db), () => attribute.delete({ id: a.id }))} />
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
</style>
