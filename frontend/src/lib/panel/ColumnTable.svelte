<script lang="ts">
  import EditTable from './EditTable.svelte'
  import type { TreeAttribute } from '../../api/response/tree'
  import { attribute } from '../../api/controller/attribute'
  import { reportSaveError, saveForm } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import RemoveButton from '../RemoveButton.svelte'
  import { treeStore } from '../state.svelte'
  import Field from './Field.svelte'
  import TextButton from './TextButton.svelte'
  import GoToTableButton from './GoToTableButton.svelte'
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

  let confirm = $state<TreeAttribute | null>(null)

  function save(a: TreeAttribute, change: AttributeChange) {
    return saveForm(() => attribute.update(attributeUpdate(a, change)))
  }

  async function remove(a: TreeAttribute) {
    confirm = null
    try {
      await saveForm(() => attribute.delete({ id: a.id }))
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<EditTable heads={['Имя', 'Тип', 'FK-таблица', 'Длина', 'Unique', 'Nullable', 'Default', '']} empty={rows.length === 0} emptyText="Колонок пока нет.">
    {#each rows as row (row.attribute.id)}
      {@const a = row.attribute}
      {@const suggested = typeDefault(a.type, a.nullable)}
      <tr>
        <td>
          <Field
            hideLabel
            label="Имя"
            value={columnNameInput(a)}
            placeholder={namePlaceholder(a.default_name, a.name_db)}
            missing={a.missing.includes('name_db')}
            disabled={rowInactive(row)}
            onsave={(v) => (columnNameEdit(a, v as string) ? save(a, { name_db: v as string }) : Promise.resolve())}
          />
          {#if a.error}<span class="error" role="alert">Тип в файле не распознан: {a.error}</span>{/if}
        </td>
        <td class="type">
          <Field hideLabel label="Тип" kind="select" options={rowTypeOptions(row, treeStore.columnTypes)} optionLabel={rowTypeLabel(row)} value={a.type} missing={a.missing.includes('type')} disabled={typeLocked(row) || rowInactive(row)} onsave={(v) => save(a, { type: v as string })} />
        </td>
        {#if row.isFk}
          <td>
            <div class="fk">
              <Field
                hideLabel
                label="FK-таблица"
                kind="select"
                options={fkTableOptions(tables, a.fk_table)}
                value={a.fk_table}
                missing={a.missing.includes('fk_table')}
                onsave={(v) => save(a, { fk_table: v as string })}
              />
              <GoToTableButton {section} table={a.fk_table} />
            </div>
          </td>
        {:else}
          <td></td>
        {/if}
        <td>
          {#if row.showLength}
            <Field hideLabel label="Длина" value={String(a.length)} disabled={rowInactive(row)} onsave={(v) => save(a, { length: Number(v) || 0 })} />
          {/if}
        </td>
        <td>
          <Field hideLabel label="Unique" kind="checkbox" value={uniqueByKey(row) || a.unique} disabled={uniqueByKey(row) || rowInactive(row)} onsave={(v) => save(a, { unique: v as boolean })} />
        </td>
        <td>
          <Field hideLabel label="Nullable" kind="checkbox" value={a.nullable} disabled={row.isPk || rowInactive(row)} onsave={(v) => save(a, { nullable: v as boolean })} />
        </td>
        <td class="default">
          <div class="default-cell">
            <Field hideLabel label="Default" value={a.default} disabled={row.isPk || rowInactive(row)} onsave={(v) => save(a, { default: v as string })} />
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
            <RemoveButton kind="column" onclick={() => (confirm = a)} />
          {/if}
        </td>
      </tr>
    {/each}
</EditTable>

{#if confirm}
  {@const target = confirm}
  <ConfirmDialog
    title={`Удалить колонку «${target.name_db}»?`}
    text="Колонка будет удалена."
    confirmLabel="Удалить"
    onconfirm={() => remove(target)}
    oncancel={() => (confirm = null)}
  />
{/if}

<style>
  /* поле и кнопка перехода в одной ячейке */
  .fk {
    display: flex;
    align-items: center;
    gap: 4px;
  }
  /* поля таблицы — по ширине колонки: таблица помещается в панель (FAQ 55) */
  td :global(input[type='text']),
  td :global(select) {
    width: 120px;
    max-width: 120px;
  }
  /* Тип уже: самое длинное название — datetime */
  td.type :global(select) {
    width: 100px;
    max-width: 100px;
  }
  /* Default шире: целиком помещается gen_random_uuid() — default ключа uuid */
  td.default :global(input[type='text']) {
    width: 150px;
    max-width: 150px;
  }
  /* поле и кнопка «auto» не сжимаются: ячейка шириной по ним, кнопка не наезжает на корзину */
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
