<script lang="ts">
  import { ENTITY } from '../dictionary'
  import ListAdd from './ListAdd.svelte'
  import CreateButton from './CreateButton.svelte'
  import { serviceCreateAction } from '../actions'
  import ReloadButton from '../ReloadButton.svelte'
  import type { TreeService } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RowGrid from './RowGrid.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let { services }: { services: TreeNode[] } = $props()
</script>

<div class="home">
  <SectionHeader heading={ENTITY.service.many} />
  <div class="reload">
    <ReloadButton />
  </div>
  <RowGrid columns={3} empty={services.length === 0}>
    {#snippet children()}
      {#each services as service (service.key)}
        <ListRow node={service}>
          {#snippet cells()}
            <span class="cell template">{(service.data as TreeService).template}</span>
          {/snippet}
          {#snippet actions()}
            <RemoveNodeButton node={service} />
          {/snippet}
        </ListRow>
      {/each}
    {/snippet}
  </RowGrid>
  <ListAdd><CreateButton action={serviceCreateAction()} /></ListAdd>
</div>

<style>
  .reload {
    margin: 8px 0 12px;
  }
  .template {
    color: var(--muted);
  }
</style>
