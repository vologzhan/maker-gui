<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import { panelCreate } from '../actions'
  import { ENTITY, FIELD } from '../dictionary'
  import type { TreeNode } from '../tree'
  import CreateButton from './CreateButton.svelte'
  import EditTable from './EditTable.svelte'
  import EndpointTableRow from './EndpointTableRow.svelte'

  let { controller }: { controller: TreeNode } = $props()

  const endpoints = $derived(controller.children.filter((c) => c.kind === 'endpoint'))
</script>

<EditTable heads={[FIELD.name, FIELD.method, FIELD.path, '']} empty={endpoints.length === 0} emptyText={ENTITY.endpoint.none}>
  {#each endpoints as endpoint (endpoint.key)}
    <EndpointTableRow node={endpoint} />
  {/each}
</EditTable>
<ListAdd><CreateButton action={panelCreate(controller)} /></ListAdd>
