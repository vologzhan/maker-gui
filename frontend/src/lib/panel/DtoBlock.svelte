<script lang="ts">
  import NameField from './NameField.svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import ListAdd from './ListAdd.svelte'
  import type { TreeDto } from '../../api/response/tree'
  import { dto } from '../../api/controller/dto'
  import AddButton from '../ui/AddButton.svelte'
  import { addProps } from '../dictionary'
  import RemoveConfirm from '../ui/RemoveConfirm.svelte'
  import { removeLabel } from '../dictionary'
  import { dtoRemoveDialog } from '../removeDialog'
  import { removeDto, saveForm, saveOrReport } from '../actions'
  import FieldTable from './FieldTable.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'
  import { addField } from './create'

  let {
    dto: d,
    dtoNames,
  }: {
    dto: TreeDto
    dtoNames: string[]
  } = $props()

</script>

<div class="dto" data-row={d.id}>
  <div class="head">
    <ControlRow gap="large">
      <NameField name={d.name} message={fieldMessage(d.errors, 'name')} onsave={(name) => saveForm(() => dto.update({ id: d.id, name }))} />
      <ControlSlot labeled>
        <RemoveConfirm label={removeLabel('dto')} onclick={() => void removeDto(d.id, dtoRemoveDialog(d))} />
      </ControlSlot>
    </ControlRow>
  </div>
  <FieldTable part="dto" fields={d.fields} {dtoNames} />
  <ListAdd><AddButton {...addProps('field')} onclick={() => addField(d.id, 'dto', '', dtoNames)} /></ListAdd>
</div>


<style>
  .dto {
    border-top: 1px solid var(--border);
    padding: 0.5rem 0 0.75rem;
  }
  .head :global(.field) {
    flex: 0 1 var(--field-max-width);
    min-width: 0;
  }
  .head :global(input) {
    width: 100%;
  }
</style>
