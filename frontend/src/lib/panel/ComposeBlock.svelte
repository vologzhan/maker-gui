<script lang="ts">
  import { untrack } from 'svelte'
  import Message from '../ui/Message.svelte'
  import { ENTITY, TEXT } from '../dictionary'
  import { composeStore } from '../compose.svelte'
  import type { TreeNode } from '../tree'
  import { composeVisible } from './compose'
  import ComposeActions from './ComposeActions.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  const state = $derived(composeStore.of(node.id))

  $effect(() => {
    const id = node.id
    untrack(() => {
      if (!composeStore.of(id).busy) void composeStore.refresh(id)
    })
  })
</script>

{#if composeVisible(state.status, state.failed)}
  <div class="compose">
    <SectionHeader level="h3" heading={TEXT.docker} />
    <ComposeActions {node} />
    {#if state.status && state.status.containers.length > 0}
      <ul>
        {#each state.status.containers as c (c.name)}
          <li>{c.name} · {c.status}{c.ports ? ` · ${c.ports}` : ''}</li>
        {/each}
      </ul>
    {:else if state.status}
      <p class="hint">{ENTITY.container.none}</p>
    {/if}
    {#if state.error}
      <Message pre text={state.error} />
    {/if}
  </div>
{/if}

<style>
  .compose {
    margin: 8px 0 12px;
    font-size: var(--font-large);
  }
</style>
