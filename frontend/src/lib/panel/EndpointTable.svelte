<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import { endpointDraftAction } from '../nodeActions'
  import { FIELD, noneLabel } from '../dictionary'
  import type { TreeNode } from '../tree'
  import ActionButton from '../ui/ActionButton.svelte'
  import EditTable from './EditTable.svelte'
  import EndpointTableRow from './EndpointTableRow.svelte'

  let { controller }: { controller: TreeNode } = $props()

  const endpoints = $derived(controller.children.filter((c) => c.kind === 'endpoint'))
</script>

<EditTable heads={[FIELD.name, FIELD.method, FIELD.path, FIELD.request, FIELD.response, '']} widths={['22%', 'var(--col-method)', '', '14rem', '14rem', 'var(--col-actions)']} minWidth="60rem" empty={endpoints.length === 0} emptyText={noneLabel('endpoint')}>
  {#each endpoints as endpoint (endpoint.key)}
    <EndpointTableRow node={endpoint} />
  {/each}
</EditTable>
<ListAdd><ActionButton action={endpointDraftAction(controller)} /></ListAdd>
