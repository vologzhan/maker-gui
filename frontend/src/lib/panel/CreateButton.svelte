<script lang="ts">
  import { runCreate, type CreateAction } from '../actions'
  import AddButton from '../ui/AddButton.svelte'

  let { action }: { action: CreateAction | null } = $props()
</script>

{#if action}
  <AddButton text={action.text} label={action.label} onclick={() => runCreate(action)} />
{/if}
