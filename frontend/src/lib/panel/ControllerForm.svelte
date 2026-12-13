<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import ListAdd from './ListAdd.svelte'
  import type { TreeController } from '../../api/response/tree'
  import ActionButton from '../ui/ActionButton.svelte'
  import { ENTITY, noneLabel } from '../dictionary'
  import { dtoAction } from '../nodeActions'
  import SectionHeader from './SectionHeader.svelte'
  import { type TreeNode } from '../tree'
  import EndpointTable from './EndpointTable.svelte'
  import DtoBlock from './DtoBlock.svelte'
  import ControllerFields from '../ui/ControllerFields.svelte'
  import PageHeader from './PageHeader.svelte'
  import { dtoNamesOfController, hasFieldsOf } from './fieldRows'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))

  const d = $derived(node.data as TreeController)
  const withFields = $derived(hasFieldsOf(node))
  const dtoNames = $derived(dtoNamesOfController(d))
</script>

<div>
  <PageHeader {node} />
  <ControllerFields {node} />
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
