<script lang="ts">
  /** Строка кнопок под заголовком «Контейнеры»: up -d, down, «↻ Обновить» (TASK 13, FAQ 6). Во время команды все заблокированы (FAQ 7). */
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
  <button onclick={onup} disabled={busy}>docker compose up -d</button>
  <button onclick={ondown} disabled={busy}>docker compose down</button>
  <button onclick={onreload} disabled={busy}>↻ Обновить</button>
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
