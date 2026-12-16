<script lang="ts">
  import Message from '../ui/Message.svelte'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import EditTable from './EditTable.svelte'
  import type { TreeAttribute } from '../../api/response/tree'
  import { attribute } from '../../api/controller/attribute'
  import { removePlain, saveForm, saveOrReport, writeAttribute } from '../actions'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { FIELD, TEXT, removeLabel, noneLabel } from '../dictionary'
  import type { Named } from '../savedName'
  import { columnRemoveDialog } from '../removeDialog'
  import { treeStore } from '../state.svelte'
  import Field from './Field.svelte'
  import TextButton from './TextButton.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'
  import { ekTableTarget, tableTarget } from './goTo'
  import { ekGroups, ekSources, ekValue, parseEkValue } from './ekTargets'
  import { ancestor } from './fieldRows'
  import { errorMessage, type TreeNode } from '../tree'
  import { typeDefault } from './columnDefault'
  import { canRemove, columnRows, fkNameFollows, fkTableOptions, rowTypeLabel, rowTypeOptions, typeLocked } from './columnRows'
  import { type AttributeChange } from './requests'

  let {
    attributes,
    tables = [],
    section = null,
    entityId = '',
    table = { name: '', saved_name: '' },
  }: { attributes: TreeAttribute[]; tables?: string[]; section?: TreeNode | null; entityId?: string; table?: Named } = $props()

  const rows = $derived(columnRows(attributes))
  const ekAll = $derived(ekSources(treeStore.roots, section ? ancestor(section, 'service') : null))

  function save(a: TreeAttribute, change: AttributeChange) {
    return saveForm(() => writeAttribute(table, a, change))
  }

  function saveFkTable(a: TreeAttribute, fkTable: string) {
    if (fkTable === '' || !fkNameFollows(a.name_db, a.fk_table, a.fk_column)) return save(a, { fk_table: fkTable })
    return saveOrReport(async () => {
      const { name } = await attribute.name({ entity_id: entityId, id: a.id, fk_table: fkTable, ek_service: '', ek_table: '' })
      await writeAttribute(table, a, { fk_table: fkTable, name_db: name })
    })
  }

  function saveEkTable(a: TreeAttribute, value: string) {
    const { service, table: ekTable } = parseEkValue(value)
    const target = { ek_service: service, ek_table: ekTable }
    if (ekTable === '' || !fkNameFollows(a.name_db, a.ek_table, a.ek_column)) return save(a, target)
    return saveOrReport(async () => {
      const { name } = await attribute.name({ entity_id: entityId, id: a.id, fk_table: '', ...target })
      await writeAttribute(table, a, { ...target, name_db: name })
    })
  }

</script>

<EditTable heads={[FIELD.name, FIELD.type, FIELD.refTable, FIELD.length, FIELD.unique, FIELD.nullable, FIELD.default, '']} widths={['', 'var(--col-type)', 'var(--col-fk)', 'var(--col-length)', 'var(--col-check)', 'var(--col-check)', '', 'var(--col-action)']} minWidth="52rem" empty={rows.length === 0} emptyText={noneLabel('column')}>
    {#each rows as row (row.attribute.id)}
      {@const a = row.attribute}
      {@const suggested = typeDefault(a.type, a.nullable)}
      <tr data-row={a.id}>
        <td>
          <Field
            hideLabel
            label={FIELD.name}
            value={a.name_db}
            message={fieldMessage(a.errors, 'name_db')} review={hasConfirm(a.errors, 'name_db')}
            onsave={(v) => save(a, { name_db: v as string })}
          />
          {#if !a.draft && errorMessage(a.errors, 'type')}<Message text={TEXT.typeUnknownInFile(errorMessage(a.errors, 'type'))} />{/if}
        </td>
        <td class="type">
          <Field hideLabel label={FIELD.type} kind="select" options={rowTypeOptions(row, treeStore.columnTypes)} optionLabel={rowTypeLabel(row)} value={a.type} message={fieldMessage(a.errors, 'type')} review={hasConfirm(a.errors, 'type')} disabled={typeLocked(row)} onsave={(v) => save(a, { type: v as string })} />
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
                message={fieldMessage(a.errors, 'fk_table')} review={hasConfirm(a.errors, 'fk_table')}
                onsave={(v) => saveFkTable(a, v as string)}
              />
            </GoToField>
          </td>
        {:else if row.isEk}
          <td>
            <GoToField target={ekTableTarget(treeStore.roots, a.ek_service, a.ek_table)}>
              <Field
                hideLabel
                label={FIELD.ekTable}
                kind="select"
                groups={ekGroups(ekAll, ekValue(a.ek_service, a.ek_table))}
                value={ekValue(a.ek_service, a.ek_table)}
                message={fieldMessage(a.errors, 'ek_table')} review={hasConfirm(a.errors, 'ek_table')}
                onsave={(v) => saveEkTable(a, v as string)}
              />
            </GoToField>
          </td>
        {:else}
          <td></td>
        {/if}
        <td>
          {#if row.showLength}
            <Field hideLabel label={FIELD.length} value={String(a.length)} onsave={(v) => save(a, { length: Number(v) || 0 })} />
          {/if}
        </td>
        <td>
          <Field hideLabel label={FIELD.unique} kind="checkbox" value={row.isPk || a.unique} disabled={row.isPk} onsave={(v) => save(a, { unique: v as boolean })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.nullable} kind="checkbox" value={a.nullable} disabled={row.isPk} onsave={(v) => save(a, { nullable: v as boolean })} />
        </td>
        <td class="default">
          <ControlRow>
            <Field hideLabel label={FIELD.default} value={a.default} disabled={row.isPk} onsave={(v) => save(a, { default: v as string })} />
            <ControlSlot><TextButton
              text={TEXT.auto}
              label={TEXT.defaultAuto}
              title={suggested === '' ? TEXT.noDefault : TEXT.defaultValue(suggested)}
              disabled={row.isPk || suggested === '' || suggested === a.default}
              onclick={() => saveOrReport(() => writeAttribute(table, a, { default: suggested }))}
            /></ControlSlot>
          </ControlRow>
        </td>
        <td class="actions">
          {#if canRemove(row)}
            <RemoveConfirm label={removeLabel('column')} onclick={() => void removePlain(a.id, columnRemoveDialog(a), () => attribute.delete({ id: a.id }))} />
          {/if}
        </td>
      </tr>
    {/each}
</EditTable>
