<script lang="ts">
  import type { TreeRelation } from '../../api/response/tree'
  import { relation } from '../../api/controller/relation'
  import { saveForm } from '../actions'
  import Field from './Field.svelte'
  import { noSave } from './readonly'
  import { relationUpdate } from './requests'

  let { relations }: { relations: TreeRelation[] } = $props()

  /** Пояснение к ⚠️ по причине предупреждения автоимени связи. */
  const warnTitles: Record<string, string> = {
    numbered: 'Имя с номером: несколько FK на одну таблицу. Задайте своё имя',
    self: 'Имя по таблице: связь таблицы с самой собой. Задайте своё имя',
    suffix: 'Имя по колонке с номером: связка таблицы с самой собой. Задайте своё имя',
    collision: 'Имя с номером: имя занято колонкой или другой связью. Задайте своё имя',
  }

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
            <div class="name">
              <Field hideLabel label="Имя" value={r.name} placeholder={r.placeholder} missing={r.missing.includes('name')} onsave={(v) => save(r, v as string)} />
              {#if r.warn}<span class="warn" title={warnTitles[r.warn] ?? 'Имя по умолчанию. Задайте своё имя'}>⚠️</span>{/if}
            </div>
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
  .name {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .warn {
    cursor: help;
  }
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
