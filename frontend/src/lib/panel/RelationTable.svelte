<script lang="ts">
  import type { TreeRelation } from '../../api/response/tree'
  import { relation } from '../../api/controller/relation'
  import { saveForm } from '../actions'
  import Field from './Field.svelte'
  import { noSave } from './readonly'
  import { relationUpdate } from './requests'

  let { relations }: { relations: TreeRelation[] } = $props()

  function save(r: TreeRelation, name: string) {
    return saveForm(() => relation.update(relationUpdate(r, name)))
  }
</script>

<div class="table">
  <table>
    <thead>
      <tr>
        <th>Имя</th>
        <th>Вид</th>
        <th>Таблица</th>
        <th>Через</th>
      </tr>
    </thead>
    <tbody>
      {#each relations as r (r.id)}
        <tr>
          <td>
            <Field hideLabel label="Имя" value={r.name} missing={r.missing.includes('name')} onsave={(v) => save(r, v as string)} />
            {#if r.missing.includes('name')}<span class="required">не заполнено</span>{/if}
          </td>
          <td><Field hideLabel label="Вид" value={r.kind} disabled onsave={noSave} /></td>
          <td><Field hideLabel label="Таблица" value={r.table} disabled onsave={noSave} /></td>
          <td><Field hideLabel label="Через" value={r.via} disabled onsave={noSave} /></td>
        </tr>
      {/each}
    </tbody>
  </table>
  {#if relations.length === 0}<p class="hint">Связей пока нет.</p>{/if}
</div>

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
  td :global(input[type='text']),
  td :global(select) {
    width: 120px;
    max-width: 120px;
  }
  .required {
    margin-left: 6px;
    font-size: 11px;
    color: var(--warn, #b26a00);
  }
</style>
