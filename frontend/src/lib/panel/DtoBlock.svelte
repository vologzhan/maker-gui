<script lang="ts">
  import NameField from './NameField.svelte'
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
  <div class="head field-row">
    <NameField name={d.name} defaultName={d.default_name} onsave={(name) => saveForm(() => dto.update({ id: d.id, name }))} />
    <div class="actions">
      <RemoveConfirm label={removeLabel('dto')} dialog={dtoRemoveDialog(d.name, d.fields.length)} onremove={() => saveOrReport(() => dto.delete({ id: d.id }))} />
    </div>
  </div>
  <FieldTable part="dto" fields={d.fields} {dtoNames} />
  <ListAdd><AddButton {...addProps('field')} onclick={() => addField(d.id, 'dto', '', dtoNames)} /></ListAdd>
</div>


<style>
  .dto {
    border-top: 1px solid var(--divider);
    padding: 8px 0 12px;
  }
  .head {
    gap: 12px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 4px;
    flex: none;
  }
</style>
