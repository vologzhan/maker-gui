<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { panelCreate, saveForm } from '../actions'
  import AddButton from '../ui/AddButton.svelte'
  import { ENTITY, FIELD, addProps } from '../dictionary'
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
  import { CONTROLLER_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))
  const endpointCreate = $derived(panelCreate(node))
  const path = follower(CONTROLLER_PATH, () => d.name, () => d.path)
</script>

<div>
  <PageHeader {node} />
  <Field
    label={FIELD.name}
    value={d.name}
    required
    missing={node.missing.includes('name')}
    oninput={path.input}
    onsave={(name) => saveForm(() => controller.update(controllerUpdate(d, { name: name as string })))}
  />
  <Field
    label={FIELD.path}
    value={path.target}
    required
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))}
  />
  <SectionHeader level="h3" heading={ENTITY.endpoint.many} />
  <RowGrid columns={4}>
    <EndpointList group={node} />
  </RowGrid>
  {#if endpointCreate}<ListAdd><CreateButton action={endpointCreate} /></ListAdd>{/if}
  {#if withFields}
    <SectionHeader level="h3" heading={ENTITY.dto.many} />
    {#each d.dtos as t (t.id)}
      <DtoBlock dto={t} {dtoNames} />
    {/each}
    {#if d.dtos.length === 0}<p class="hint">{ENTITY.dto.none}</p>{/if}
    <ListAdd><AddButton {...addProps('dto')} onclick={() => addDto(d.id)} /></ListAdd>
  {/if}
</div>
