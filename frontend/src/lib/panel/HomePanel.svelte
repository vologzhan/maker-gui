<script lang="ts">
  import { ENTITY, FIELD } from '../dictionary'
  import ListAdd from './ListAdd.svelte'
  import ActionButton from '../ui/ActionButton.svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { fieldMessage } from '../ui/fieldErrors'
  import { service as serviceApi } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import { serviceUpdate } from './requests'
  import { treeStore } from '../state.svelte'
  import { reloadAction, serviceDraftAction } from '../nodeActions'
  import Field from './Field.svelte'
  import type { TreeService } from '../../api/response/tree'
  import type { TreeNode } from '../tree'
  import ListRow from './ListRow.svelte'
  import RowGrid from './RowGrid.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let { services }: { services: TreeNode[] } = $props()

  const started = new SvelteSet<string>()
  $effect(() => {
    for (const s of services) if ((s.data as TreeService).draft) started.add(s.id)
  })
</script>

<div class="home">
  <SectionHeader heading={ENTITY.service.many} />
  <div class="reload">
    <ActionButton action={reloadAction()} />
  </div>
  <RowGrid columns={3} empty={services.length === 0}>
    {#snippet children()}
      {#each services as service (service.key)}
        {#snippet nameField()}
          <Field hideLabel label={FIELD.name} value={service.name} message={fieldMessage(service.errors, 'name')} onsave={(name) => saveForm(() => serviceApi.update(serviceUpdate(service.data as TreeService, { name: name as string })))} />
        {/snippet}
        <ListRow node={service} name={started.has(service.id) ? nameField : undefined}>
          {#snippet cells()}
            {#if (service.data as TreeService).draft}
              <Field hideLabel label={FIELD.template} kind="select" options={treeStore.templates} value={(service.data as TreeService).template} onsave={(template) => saveForm(() => serviceApi.update(serviceUpdate(service.data as TreeService, { template: template as string })))} />
            {:else}
              <span class="cell template">{(service.data as TreeService).template}</span>
            {/if}
          {/snippet}
          {#snippet actions()}
            <RemoveNodeButton node={service} />
          {/snippet}
        </ListRow>
      {/each}
    {/snippet}
  </RowGrid>
  <ListAdd><ActionButton action={serviceDraftAction()} /></ListAdd>
</div>

<style>
  .reload {
    margin: 8px 0 12px;
  }
  .template {
    color: var(--muted);
  }
</style>
