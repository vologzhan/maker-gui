<script lang="ts">
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { dto } from '../../api/controller/dto'
  import { reportSaveError, saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import DtoBlock from './DtoBlock.svelte'
  import Field from './Field.svelte'
  import { dtoNamesOfController, hasFieldsOf, newDtoName } from './fieldRows'
  import { controllerUpdate } from './requests'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))

  async function addDto() {
    try {
      await saveForm(() => dto.create({ controller_id: d.id, id: crypto.randomUUID(), name: newDtoName(d.dtos) }))
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<div>
  <h2>Контроллер</h2>
  <Field
    label="Имя"
    value={d.name}
    missing={node.missing.includes('name')}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { name: v as string })))}
  />
  <Field
    label="Путь"
    value={d.path}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))}
  />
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
