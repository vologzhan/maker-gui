<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    heads,
    widths,
    minWidth,
    empty,
    emptyText,
    children,
  }: { heads: string[]; widths: string[]; minWidth: string; empty: boolean; emptyText: string; children: Snippet } = $props()
</script>

<div class="table">
  <table style:min-width={minWidth}>
    <colgroup>
      {#each widths as width, i (i)}<col style:width={width || undefined} />{/each}
    </colgroup>
    <thead>
      <tr>
        {#each heads as head, i (i)}<th>{head}</th>{/each}
      </tr>
    </thead>
    <tbody>
      {@render children()}
    </tbody>
  </table>
  {#if empty}<p class="hint">{emptyText}</p>{/if}
</div>

<style>
  .table {
    margin-left: -0.25rem;
    overflow-x: auto;
  }
  table {
    width: 100%;
    table-layout: fixed;
    border-collapse: collapse;
  }
  th {
    text-align: left;
    color: var(--label);
    font-weight: 500;
    padding: 0.25rem 0.5rem 0.25rem 0;
    white-space: nowrap;
  }
  th:first-child,
  tbody :global(td:first-child) {
    padding-left: 0.25rem;
  }
  tbody :global(td) {
    vertical-align: top;
    padding: 0.25rem 0.5rem 0.25rem 0;
  }
  tbody :global(tr:hover) {
    background: var(--badge);
  }
  tbody :global(td:first-child) {
    border-radius: 4px 0 0 4px;
  }
  tbody :global(td:last-child) {
    border-radius: 0 4px 4px 0;
  }
  tbody :global(td .field) {
    margin-bottom: 0;
    align-self: stretch;
    min-width: 0;
  }
  tbody :global(td .control-row > .field) {
    flex: 1;
  }
  tbody :global(td input[type='text']),
  tbody :global(td select) {
    width: 100%;
    max-width: none;
  }
  .hint {
    margin-left: 0.25rem;
  }
</style>
