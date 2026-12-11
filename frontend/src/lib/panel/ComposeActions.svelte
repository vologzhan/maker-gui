<script lang="ts">
  import { TEXT } from '../dictionary'
  let {
    busy = false,
    onup,
    ondown,
    onreload,
  }: {
    busy?: boolean
    onup: () => void
    ondown: () => void
    onreload: () => void
  } = $props()
</script>

<div class="compose-actions">
  <button onclick={onup} disabled={busy}>{TEXT.composeUp}</button>
  <button onclick={ondown} disabled={busy}>{TEXT.composeDown}</button>
  <button onclick={onreload} disabled={busy}>{TEXT.refresh}</button>
</div>

<style>
  .compose-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin: 4px 0 8px;
  }
</style>
