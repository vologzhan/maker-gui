<script lang="ts">
  import { untrack } from 'svelte'
  import { fieldMessage } from '../ui/fieldErrors'
  import { setIssueNode } from '../issues.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { saveForm } from '../actions'
  import ActionButton from '../ui/ActionButton.svelte'
  import { ENTITY, FIELD, noneLabel } from '../dictionary'
  import { dtoAction } from '../nodeActions'
  import SectionHeader from './SectionHeader.svelte'
  import { type TreeNode } from '../tree'
  import EndpointTable from './EndpointTable.svelte'
  import DtoBlock from './DtoBlock.svelte'
  import Field from './Field.svelte'
  import PageHeader from './PageHeader.svelte'
  import { dtoNamesOfController, hasFieldsOf } from './fieldRows'
  import { controllerUpdate } from './requests'
  import { CONTROLLER_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))
  const path = follower(CONTROLLER_PATH, () => d.name, () => d.path)
</script>

<div>
  <PageHeader {node} />
  <Field
    label={FIELD.name}
    value={d.name}
    message={fieldMessage(node.errors, 'name')}
    oninput={path.input}
    onsave={(name) => saveForm(() => controller.update(controllerUpdate(d, { name: name as string })))}
  />
  <Field
    label={FIELD.path}
    value={path.target}
    message={fieldMessage(node.errors, 'path')}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))}
  />
  <SectionHeader level="h3" heading={ENTITY.endpoint.many} />
  <EndpointTable controller={node} />
  {#if withFields}
    <SectionHeader level="h3" heading={ENTITY.dto.many} />
    {#each d.dtos as t (t.id)}
      <DtoBlock dto={t} {dtoNames} />
    {/each}
    {#if d.dtos.length === 0}<p class="hint">{noneLabel('dto')}</p>{/if}
    <ListAdd><ActionButton action={dtoAction(node)} /></ListAdd>
  {/if}
</div>
