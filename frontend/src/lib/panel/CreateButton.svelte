<script lang="ts">
  import { runCreate, type CreateAction } from '../actions'
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'

  /** Плюс в заголовке раздела или строке: ничего не рисует, если создавать нечего. */
  let { action }: { action: CreateAction | null } = $props()
</script>

{#if action}
  <IconButton icon={icons.plus} label={action.label} onclick={() => runCreate(action)} />
{/if}
