<script lang="ts">
  import ActionButton from '../ui/ActionButton.svelte'
  import type { MenuGroup } from '../nodeActions'

  let { group }: { group: MenuGroup } = $props()
</script>

<div class="action-row">
  {#each group.items as action (action.text)}<ActionButton {action} />{/each}
</div>

<style>
  .action-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    margin: 0.25rem 0 0.5rem;
  }
</style>
