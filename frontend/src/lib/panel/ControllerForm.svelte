<script lang="ts">
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { dto } from '../../api/controller/dto'
  import { reportSaveError, saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import EndpointList from './EndpointList.svelte'
  import DtoBlock from './DtoBlock.svelte'
  import Field from './Field.svelte'
  import PanelHeader from './PanelHeader.svelte'
  import { dtoNamesOfController, hasFieldsOf } from './fieldRows'
  import { controllerUpdate } from './requests'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))

  async function addDto() {
    try {
      await saveForm(() => dto.create({ controller_id: d.id, id: crypto.randomUUID(), name: '' }))
    } catch (error) {
      reportSaveError(error)
    }
  }

</script>

<div>
  <PanelHeader {node} heading="Группа контроллеров" />
  <Field
    label="Имя"
    value={nameInput(d.default_name, d.name)}
    missing={node.missing.includes('name')}
    onsave={(v) => (hasNameEdit(d.default_name, v as string) ? saveForm(() => controller.update(controllerUpdate(d, { name: v as string }))) : Promise.resolve())}
  />
  <Field
    label="Путь"
    value={d.path}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))}
  />
  <h3>Endpoint</h3>
  <EndpointList group={node} />
  {#if withFields}
    <h3>Типы DTO</h3>
    {#each d.dtos as t (t.id)}
      <DtoBlock dto={t} {dtoNames} />
    {/each}
    {#if d.dtos.length === 0}<p class="hint">Типов пока нет.</p>{/if}
    <button onclick={addDto}>+ Тип</button>
  {/if}
</div>

<style>
  .hint {
    color: #7a8294;
  }
</style>
