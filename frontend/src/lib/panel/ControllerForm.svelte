<script lang="ts">
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { panelCreate, saveForm } from '../actions'
  import AddButton from '../AddButton.svelte'
  import CreateButton from './CreateButton.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import { addDto } from './create'
  import type { TreeNode } from '../tree'
  import EndpointList from './EndpointList.svelte'
  import RowGrid from './RowGrid.svelte'
  import DtoBlock from './DtoBlock.svelte'
  import Field from './Field.svelte'
  import PageHeader from './PageHeader.svelte'
  import { dtoNamesOfController, hasFieldsOf } from './fieldRows'
  import { controllerUpdate } from './requests'
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))
  const endpointCreate = $derived(panelCreate(node))

</script>

<div>
  <PageHeader {node} />
  <Field
    label="Имя"
    value={nameInput(d.default_name, d.name)}
    placeholder={namePlaceholder(d.default_name, d.name)}
    missing={node.missing.includes('name')}
    onsave={(v) => (hasNameEdit(d.default_name, v as string) ? saveForm(() => controller.update(controllerUpdate(d, { name: v as string }))) : Promise.resolve())}
  />
  <Field
    label="Путь"
    value={d.path}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))}
  />
  <SectionHeader level="h3" heading="Endpoints">
    {#snippet actions()}
      <CreateButton action={endpointCreate} />
    {/snippet}
  </SectionHeader>
  <RowGrid columns={4}>
    <EndpointList group={node} />
  </RowGrid>
  {#if withFields}
    <SectionHeader level="h3" heading="Типы DTO">
      {#snippet actions()}
        <AddButton kind="dto" onclick={() => addDto(d.id)} />
      {/snippet}
    </SectionHeader>
    {#each d.dtos as t (t.id)}
      <DtoBlock dto={t} {dtoNames} />
    {/each}
    {#if d.dtos.length === 0}<p class="hint">Типов пока нет.</p>{/if}
  {/if}
</div>
