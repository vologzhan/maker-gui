<script lang="ts">
  import type { TreeAttribute } from '../../api/response/tree'
  import { attribute } from '../../api/controller/attribute'
  import { reportSaveError, saveForm } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import { treeStore } from '../state.svelte'
  import Field from './Field.svelte'
  import { columnRows, createColumnBody } from './columnRows'
  import { attributeUpdate, type AttributeChange } from './requests'
  import { hasNameEdit, nameInput } from '../names'

  let {
    entityId,
    attributes,
  }: {
    entityId: string
    attributes: TreeAttribute[]
  } = $props()

  const rows = $derived(columnRows(attributes))
  const types = $derived(['', ...treeStore.columnTypes])

  let confirm = $state<TreeAttribute | null>(null)

  function save(a: TreeAttribute, change: AttributeChange) {
    return saveForm(() => attribute.update(attributeUpdate(a, change)))
  }

  async function add() {
    try {
      await saveForm(() => attribute.create(createColumnBody(entityId, crypto.randomUUID())))
    } catch (error) {
      reportSaveError(error)
    }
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

<div class="table">
  <table>
    <thead>
      <tr>
        <th>Имя</th>
        <th>Тип</th>
        <th>Длина</th>
        <th>NULL</th>
        <th>PK</th>
        <th>Default</th>
        <th>FK-таблица</th>
        <th>FK-тип</th>
        <th></th>
      </tr>
    </thead>
    <tbody>
      {#each rows as row (row.attribute.id)}
        {@const a = row.attribute}
        <tr>
          <td>
            <Field
              hideLabel
              label="Имя"
              value={nameInput(a.default_name, a.name_db)}
              missing={a.missing.includes('name_db')}
              onsave={(v) => (hasNameEdit(a.default_name, v as string) ? save(a, { name_db: v as string }) : Promise.resolve())}
            />
            {#if a.error}<span class="error" role="alert">Тип в файле не распознан: {a.error}</span>{/if}
          </td>
          <td>
            <Field hideLabel label="Тип" kind="select" options={types} value={a.type} missing={a.missing.includes('type')} onsave={(v) => save(a, { type: v as string })} />
          </td>
          <td>
            {#if row.showLength}
              <Field hideLabel label="Длина" value={String(a.length)} onsave={(v) => save(a, { length: Number(v) || 0 })} />
            {/if}
          </td>
          <td>
            <Field hideLabel label="NULL" kind="checkbox" value={a.nullable} onsave={(v) => save(a, { nullable: v as boolean })} />
          </td>
          <td>
            <Field hideLabel label="PK" kind="checkbox" value={a.primary_key} onsave={(v) => save(a, { primary_key: v as boolean })} />
          </td>
          <td>
            <Field hideLabel label="Default" value={a.default} onsave={(v) => save(a, { default: v as string })} />
          </td>
          <td>
            <Field hideLabel label="FK-таблица" value={a.fk_table} onsave={(v) => save(a, { fk_table: v as string })} />
          </td>
          <td>
            <Field hideLabel label="FK-тип" value={a.fk_type} onsave={(v) => save(a, { fk_type: v as string })} />
          </td>
          <td>
            <button onclick={() => (confirm = a)}>Удалить</button>
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
  {#if rows.length === 0}<p class="hint">Колонок пока нет.</p>{/if}
  <button onclick={add}>+ Колонка</button>
</div>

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
    vertical-align: top;
    padding: 4px 8px 4px 0;
  }
  td :global(.field) {
    margin-bottom: 0;
  }
  .error {
    display: block;
    color: #a12020;
  }
  .hint {
    color: #7a8294;
  }
</style>
