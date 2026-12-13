<script lang="ts">
  import { runAction, type MenuItem } from '../actions'
  import AddButton from './AddButton.svelte'

  let { action, role, onclick }: { action: MenuItem | null; role?: string; onclick?: () => void } = $props()

  function click() {
    if (onclick) onclick()
    else if (action && (action.op === 'create' || action.op === 'run')) void runAction(action)
  }

  const isAdd = $derived(action?.op === 'create' || (action?.op === 'run' && action.style !== 'plain'))
  const muted = $derived(action?.op === 'run' && action.style === 'add-muted')
  const disabled = $derived(action?.op === 'run' && action.disabled === true)
</script>

{#if action}
  {#if isAdd}
    <AddButton text={action.text} label={action.label} {role} {disabled} {muted} onclick={click} />
  {:else}
    <button class:danger={action.op === 'delete'} {role} {disabled} onclick={click}>{action.text}</button>
  {/if}
{/if}

<style>
  .danger {
    color: var(--danger);
  }
</style>
