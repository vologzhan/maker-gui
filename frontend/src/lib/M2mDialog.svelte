<script lang="ts">
  import { createM2m } from './actions'
  import { linkTableOptions } from './m2mDialog.svelte'
  import type { TreeNode } from './tree'

  /** Выбор двух таблиц связки many-to-many (FAQ 57): связка создаётся сразу с FK-колонками на них. */
  let { anchor, onclose }: { anchor: TreeNode; onclose: () => void } = $props()

  const options = $derived(linkTableOptions(anchor))
  let first = $state('')
  let second = $state('')
  const ready = $derived(first !== '' && second !== '')

  function submit() {
    if (!ready) return
    onclose()
    void createM2m(anchor, [first, second])
  }

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={onkeydown} />

{#snippet choices()}
  <option value="" disabled>— выберите —</option>
  {#each options as name (name)}
    <option value={name}>{name}</option>
  {/each}
{/snippet}

<div class="backdrop" role="presentation">
  <div class="dialog" role="dialog" aria-modal="true" aria-label="Связь many-to-many">
    <h3>Связь many-to-many</h3>
    <p>Выберите две таблицы: связка получит FK-колонки на них.</p>
    <label>
      Первая таблица
      <select bind:value={first}>{@render choices()}</select>
    </label>
    <label>
      Вторая таблица
      <select bind:value={second}>{@render choices()}</select>
    </label>
    <div class="actions">
      <button onclick={onclose}>Отмена</button>
      <button class="primary" disabled={!ready} onclick={submit}>Создать</button>
    </div>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 30;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgb(0 0 0 / 0.25);
  }
  .dialog {
    width: 380px;
    padding: 16px;
    background: #fff;
    border-radius: 6px;
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.2);
  }
  h3 {
    margin: 0 0 8px;
  }
  p {
    margin: 0 0 12px;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 12px;
    font-size: 13px;
  }
  select {
    font: inherit;
    padding: 4px 6px;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  .actions button {
    font: inherit;
    padding: 4px 12px;
    cursor: pointer;
  }
  .primary {
    color: #fff;
    background: var(--accent);
    border: none;
    border-radius: 4px;
  }
  .primary:disabled {
    opacity: 0.4;
    cursor: default;
  }
</style>
