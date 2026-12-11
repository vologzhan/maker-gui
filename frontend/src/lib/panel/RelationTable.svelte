<script lang="ts">
  import EditTable from './EditTable.svelte'
  import type { TreeRelation } from '../../api/response/tree'
  import { relation } from '../../api/controller/relation'
  import { saveForm } from '../actions'
  import Field from './Field.svelte'
  import { noSave } from './readonly'
  import { relationUpdate } from './requests'
  import GoToTableButton from './GoToTableButton.svelte'
  import type { TreeNode } from '../tree'

  let { relations, section = null }: { relations: TreeRelation[]; section?: TreeNode | null } = $props()


  function save(r: TreeRelation, name: string) {
    return saveForm(() => relation.update(relationUpdate(r, name)))
  }
</script>

<EditTable heads={['Имя', 'Тип', 'Таблица', 'JoinFrom', 'JoinTo']} empty={relations.length === 0} emptyText="Связей пока нет.">
    {#each relations as r (r.id)}
      <tr>
        <td>
          <Field
            hideLabel
            label="Имя"
            value={r.name}
            placeholder={r.placeholder}
            missing={r.missing.includes('name')}
            warning={r.warn ? 'change me' : ''}
            onsave={(v) => save(r, v as string)}
          />
          {#if r.missing.includes('name')}<span class="required">не заполнено</span>{/if}
        </td>
        <td><Field hideLabel label="Тип" value={r.kind} disabled onsave={noSave} /></td>
        <td>
          <div class="fk">
            <Field hideLabel label="Таблица" value={r.table} disabled onsave={noSave} />
            <GoToTableButton {section} table={r.table} />
          </div>
        </td>
        <td><Field hideLabel label="JoinFrom" value={r.join_from} disabled onsave={noSave} /></td>
        <td><Field hideLabel label="JoinTo" value={r.join_to} disabled onsave={noSave} /></td>
      </tr>
    {/each}
</EditTable>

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
  .required {
    margin-left: 6px;
    font-size: var(--font-small);
    color: var(--warn, #b26a00);
  }
</style>
