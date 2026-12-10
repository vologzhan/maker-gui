<script lang="ts">
  import { runCreate, type CreateAction } from '../actions'
  import AddButton from '../AddButton.svelte'

  /** Плюс «+ <что>» по действию создания: ничего не рисует, если создавать нечего. */
  let { action }: { action: CreateAction | null } = $props()
</script>

{#if action}
  <AddButton kind={action.kind} onclick={() => runCreate(action)} />
{/if}
