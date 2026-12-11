<script lang="ts">
  import { runCreate, type CreateAction } from '../actions'
  import AddButton from '../AddButton.svelte'
  import { M2M_ADD_TEXT } from '../labels'

  let { action }: { action: CreateAction | null } = $props()
</script>

{#if action}
  {@const kind = action.request.kind}
  {#if kind === 'm2m'}
    <AddButton kind="entity" text={M2M_ADD_TEXT} label={action.label} onclick={() => runCreate(action)} />
  {:else}
    <AddButton {kind} onclick={() => runCreate(action)} />
  {/if}
{/if}
