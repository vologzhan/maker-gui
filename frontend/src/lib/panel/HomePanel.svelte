<script lang="ts">
  import ListAdd from './ListAdd.svelte'
  import AddServiceButton from '../AddServiceButton.svelte'
  import ReloadButton from '../ReloadButton.svelte'
  import type { TreeService } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RowGrid from './RowGrid.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import SectionHeader from './SectionHeader.svelte'

  /** Главная «Сервисы»: открывается по пустому адресу (FAQ 3). Стрелки назад нет. */
  let { services }: { services: TreeNode[] } = $props()
</script>

<div class="home">
  <SectionHeader heading="Сервисы" />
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
  <ListAdd><AddServiceButton /></ListAdd>
</div>

<style>
  .reload {
    margin: 8px 0 12px;
  }
  .template {
    color: var(--muted);
  }
</style>
