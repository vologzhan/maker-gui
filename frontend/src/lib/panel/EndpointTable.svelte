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
  const manual = $derived(controller.kind === 'client')
  const widths = $derived(
    manual
      ? ['18%', 'var(--col-method)', '', '11rem', '11rem', '6rem', '6rem', 'var(--col-actions)']
      : ['22%', 'var(--col-method)', '', '14rem', '14rem', 'var(--col-actions)'],
  )
</script>

<EditTable
  heads={[FIELD.name, FIELD.method, FIELD.path, FIELD.request, FIELD.response, ...(manual ? [FIELD.timeout, FIELD.retries] : []), '']}
  {widths}
  minWidth={manual ? '64rem' : '60rem'}
  empty={endpoints.length === 0}
  emptyText={noneLabel('endpoint')}
>
  {#each endpoints as endpoint (endpoint.key)}
    <EndpointTableRow node={endpoint} />
  {/each}
</EditTable>
<ListAdd><ActionButton action={endpointDraftAction(controller)} /></ListAdd>
