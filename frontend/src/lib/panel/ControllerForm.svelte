<script lang="ts">
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { dto } from '../../api/controller/dto'
  import { deleteNode, reportSaveError, saveForm } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import type { TreeNode } from '../tree'
  import ChildList from './ChildList.svelte'
  import DtoBlock from './DtoBlock.svelte'
  import Field from './Field.svelte'
  import { dtoNamesOfController, hasFieldsOf } from './fieldRows'
  import { controllerUpdate } from './requests'
  import { hasNameEdit, nameInput } from '../names'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))
  let confirm = $state(false)

  async function addDto() {
    try {
      await saveForm(() => dto.create({ controller_id: d.id, id: crypto.randomUUID(), name: '' }))
    } catch (error) {
      reportSaveError(error)
    }
  }

  async function remove() {
    confirm = false
    try {
      await deleteNode(node)
    } catch (error) {
      reportSaveError(error)
    }
  }
</script>

<div>
  <h2>Контроллер</h2>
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
  <ChildList {node} />
  {#if withFields}
    <h3>Типы DTO</h3>
    {#each d.dtos as t (t.id)}
      <DtoBlock dto={t} {dtoNames} />
    {/each}
    {#if d.dtos.length === 0}<p class="hint">Типов пока нет.</p>{/if}
    <button onclick={addDto}>+ Тип</button>
  {/if}
  <button onclick={() => (confirm = true)}>Удалить контроллер</button>
</div>

{#if confirm}
  <ConfirmDialog
    title={`Удалить контроллер «${d.name}»?`}
    text="Контроллер и его endpoint будут удалены."
    confirmLabel="Удалить"
    onconfirm={remove}
    oncancel={() => (confirm = false)}
  />
{/if}

<style>
  .hint {
    color: #7a8294;
  }
</style>
