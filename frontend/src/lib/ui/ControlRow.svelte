<script lang="ts">
  import type { Snippet } from 'svelte'

  let { gap = 'small', wrap = false, children }: { gap?: 'small' | 'large'; wrap?: boolean; children: Snippet } = $props()
</script>

<div class="control-row {gap}" class:wrap>
  {@render children()}
</div>

<style>
  .control-row {
    --field-gap: 0px;
    display: flex;
    align-items: flex-start;
  }
  .small {
    gap: 0.25rem;
  }
  .large {
    gap: 0.75rem;
  }
  .wrap {
    flex-wrap: wrap;
  }
</style>
