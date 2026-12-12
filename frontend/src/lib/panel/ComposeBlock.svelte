<script lang="ts">
  import { untrack } from 'svelte'
  import StatusDot from '../ui/StatusDot.svelte'
  import { noneLabel } from '../dictionary'
  import { composeStore } from '../compose.svelte'
  import { dockerGroup } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import { composeVisible, dockerStatus } from './compose'
  import ServiceSection from './ServiceSection.svelte'

  let { node }: { node: TreeNode } = $props()

  const state = $derived(composeStore.of(node.id))
  const status = $derived(dockerStatus(state))

  $effect(() => {
    const id = node.id
    untrack(() => {
      if (!composeStore.of(id).busy) void composeStore.load(id)
    })
  })
</script>

{#if composeVisible(state.status, state.failed)}
  <ServiceSection group={dockerGroup(node)} error={state.error}>
    {#snippet meta()}{#if status}<StatusDot {...status} labeled />{/if}{/snippet}
    {#if state.status && state.status.containers.length > 0}
      <ul>
        {#each state.status.containers as c (c.name)}
          <li>{c.name} · {c.status}{c.ports ? ` · ${c.ports}` : ''}</li>
        {/each}
      </ul>
    {:else if state.status}
      <p class="hint">{noneLabel('container')}</p>
    {/if}
  </ServiceSection>
{/if}
