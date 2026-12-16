<script lang="ts">
  import Message from '../ui/Message.svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import EditTable from './EditTable.svelte'
  import NameField from './NameField.svelte'
  import type { TreeDto, TreeField } from '../../api/response/tree'
  import type { DtoSection, TreeNode } from '../tree'
  import { errorMessage } from '../tree'
  import { removeField, saveForm, writeField } from '../actions'
  import { hasConfirm } from '../ui/fieldErrors'
  import { headerHint, OBJECT_TYPE, type SourceFlags } from '../fieldType'
  import { treeStore } from '../state.svelte'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import GoToField from '../ui/GoToField.svelte'
  import SourceChecks from '../ui/SourceChecks.svelte'
  import { FIELD, TEXT, removeLabel, noneLabel } from '../dictionary'
  import { fieldRemoveDialog } from '../removeDialog'
  import Field from './Field.svelte'
  import { dtoSelectGroups } from './fieldRows'
  import { dtoTarget } from './goTo'
  import type { FieldChange } from './requests'

  let { node }: { node: TreeNode } = $props()

  const section = $derived(node.section as DtoSection)
  const fields = $derived((node.data as TreeDto).fields)
  const hasSource = $derived(section === 'request')
  const groups = $derived(dtoSelectGroups(node, section))

  function save(f: TreeField, change: FieldChange) {
    return saveForm(() => writeField(f, change))
  }

  function changeType(f: TreeField, type: string) {
    return save(f, { type, dto_id: type === OBJECT_TYPE ? undefined : '' })
  }

  function sourcesOf(f: TreeField): SourceFlags {
    return { from_path: f.from_path, from_header: f.from_header, from_body: f.from_body, from_query: f.from_query }
  }

  const heads = $derived([FIELD.name, FIELD.type, FIELD.array, FIELD.optional, ...(hasSource ? [FIELD.source] : []), ''])
</script>

<EditTable heads={heads} widths={['', '', 'var(--col-check)', 'var(--col-check)', ...(hasSource ? ['var(--col-source)'] : []), 'var(--col-action)']} minWidth="31rem" empty={fields.length === 0} emptyText={noneLabel('field')}>
    {#each fields as f (f.id)}
      <tr data-row={f.id}>
        <td>
          <NameField hideLabel name={f.name} message={fieldMessage(f.errors, 'name')} review={hasConfirm(f.errors, 'name')} onsave={(name) => save(f, { name })} />
          {#if !f.draft && errorMessage(f.errors, 'type')}<Message text={TEXT.typeUnknownInCode(errorMessage(f.errors, 'type'))} />{/if}
        </td>
        <td>
          <ControlRow>
            <Field hideLabel label={FIELD.type} kind="select" options={treeStore.fieldTypes} value={f.type} message={fieldMessage(f.errors, 'type')} review={hasConfirm(f.errors, 'type')} onsave={(v) => changeType(f, v as string)} />
            {#if f.type === OBJECT_TYPE}
              <GoToField target={dtoTarget(node, f.dto_id)}>
                <Field hideLabel label={FIELD.dto} kind="select" {groups} value={f.dto_id ?? ''} message={fieldMessage(f.errors, 'dto_id')} review={hasConfirm(f.errors, 'dto_id')} onsave={(v) => save(f, { dto_id: v as string })} />
              </GoToField>
            {/if}
          </ControlRow>
        </td>
        <td>
          <Field hideLabel label={FIELD.array} kind="checkbox" value={f.array} onsave={(v) => save(f, { array: v as boolean })} />
        </td>
        <td>
          <Field hideLabel label={FIELD.optional} kind="checkbox" value={f.optional} onsave={(v) => save(f, { optional: v as boolean })} />
        </td>
        {#if hasSource}
          <td>
            <SourceChecks sources={sourcesOf(f)} header={f.header} hint={headerHint(f.name)} message={fieldMessage(f.errors, 'sources')} headerMessage={fieldMessage(f.errors, 'header')} review={hasConfirm(f.errors, 'sources') || hasConfirm(f.errors, 'header')} onsave={(change) => save(f, change)} />
          </td>
        {/if}
        <td class="actions">
          <RemoveConfirm label={removeLabel('field')} onclick={() => void removeField(f.id, fieldRemoveDialog(f))} />
        </td>
      </tr>
    {/each}
</EditTable>
