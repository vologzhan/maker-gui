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
  import { saveForm, saveOrReport } from '../actions'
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

<div class="dto">
  <div class="head">
    <ControlRow gap="large">
      <NameField name={d.name} message={fieldMessage(d.errors, 'name')} onsave={(name) => saveForm(() => dto.update({ id: d.id, name }))} />
      <ControlSlot labeled>
        <RemoveConfirm label={removeLabel('dto')} dialog={dtoRemoveDialog(d.name, d.fields.length)} onremove={() => saveOrReport(() => dto.delete({ id: d.id }))} />
      </ControlSlot>
    </ControlRow>
  </div>
  <FieldTable part="dto" fields={d.fields} {dtoNames} />
  <ListAdd><AddButton {...addProps('field')} onclick={() => addField(d.id, 'dto', '', dtoNames)} /></ListAdd>
</div>


<style>
  .dto {
    border-top: 1px solid var(--border);
    padding: 8px 0 12px;
  }
</style>
