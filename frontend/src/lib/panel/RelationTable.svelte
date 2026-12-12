<script lang="ts">
  import { FIELD, TEXT, noneLabel } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import EditTable from './EditTable.svelte'
  import type { TreeRelation } from '../../api/response/tree'
  import { relation } from '../../api/controller/relation'
  import { saveForm } from '../actions'
  import Field from './Field.svelte'
  import { noSave } from './readonly'
  import { relationUpdate } from './requests'
  import GoToField from '../ui/GoToField.svelte'
  import { tableTarget } from './goTo'
  import { type TreeNode } from '../tree'

  let { relations, section = null }: { relations: TreeRelation[]; section?: TreeNode | null } = $props()

  function save(r: TreeRelation, name: string) {
    return saveForm(() => relation.update(relationUpdate(r, name)))
  }
</script>

<EditTable heads={[FIELD.name, FIELD.type, FIELD.table, FIELD.joinFrom, FIELD.joinTo]} empty={relations.length === 0} emptyText={noneLabel('relation')}>
    {#each relations as r (r.id)}
      <tr>
        <td>
          <Field
            hideLabel
            label={FIELD.name}
            value={r.name}
            placeholder={r.placeholder}
            message={fieldMessage(r.errors, 'name')}
            warning={r.warn ? TEXT.changeMe : ''}
            onsave={(v) => save(r, v as string)}
          />
        </td>
        <td><Field hideLabel label={FIELD.type} value={r.kind} disabled onsave={noSave} /></td>
        <td>
          <GoToField target={tableTarget(section, r.table)}>
            <Field hideLabel label={FIELD.table} value={r.table} disabled onsave={noSave} />
          </GoToField>
        </td>
        <td><Field hideLabel label={FIELD.joinFrom} value={r.join_from} disabled onsave={noSave} /></td>
        <td><Field hideLabel label={FIELD.joinTo} value={r.join_to} disabled onsave={noSave} /></td>
      </tr>
    {/each}
</EditTable>

<style>
  td :global(input[type='text']),
  td :global(select) {
    width: var(--input-width);
    max-width: var(--input-width);
  }
</style>
