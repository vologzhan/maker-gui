<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    heads,
    empty,
    emptyText,
    children,
  }: { heads: string[]; empty: boolean; emptyText: string; children: Snippet } = $props()
</script>

<div class="table">
  <table>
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
    margin-left: -4px;
  }
  table {
    border-collapse: collapse;
  }
  th {
    text-align: left;
    color: var(--label);
    font-weight: 500;
    padding: 4px 8px 4px 0;
    white-space: nowrap;
  }
  th:first-child,
  tbody :global(td:first-child) {
    padding-left: 4px;
  }
  tbody :global(td) {
    vertical-align: top;
    padding: 4px 8px 4px 0;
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
  }
  .hint {
    margin-left: 4px;
  }
</style>
