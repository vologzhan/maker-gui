<script module lang="ts">
  import type { LinkRow } from '../linkedRows'

  export type LinkCell = { caption: string; value: string }

  export type LinkView = LinkRow & { cells: LinkCell[]; marks: string[]; usedBy?: string[] }
</script>

<script lang="ts">
  import ChoiceRow from './ChoiceRow.svelte'
  import { TEXT, actionTitle } from '../dictionary'
  import { actionOf, applyAll, columnsOf, setChoice, shownRows, summary, type Choices } from '../linkedRows'

  let { links, choices, onchange }: { links: LinkView[]; choices: Choices; onchange: (next: Choices) => void } = $props()

  const shown = $derived(shownRows(links, choices))
  const columns = $derived(columnsOf(links))
</script>

{#if shown.length > 0}
  <div class="list" style:--cols={columns.length}>
    <div class="head">
      <span></span>
      {#each columns as action (action)}
        <span class="col">
          <span class="title" aria-hidden="true">{actionTitle(action)}</span>
          <button type="button" class="all" aria-label={TEXT.allOf(actionTitle(action))} onclick={() => onchange(applyAll(links, choices, action))}>
            {TEXT.all}
          </button>
        </span>
      {/each}
    </div>
    <div class="rows">
      {#each shown as s (s.row.id)}
        <ChoiceRow
          id={s.row.id}
          cells={s.row.cells}
          marks={s.row.marks}
          usedBy={s.row.usedBy ?? []}
          kind={s.row.kind}
          depth={s.depth}
          parent={s.parent}
          {columns}
          actions={s.row.actions}
          value={actionOf(s.row, choices)}
          onpick={(action) => onchange(setChoice(choices, s.row.id, action))}
        />
      {/each}
    </div>
  </div>
  <p class="live" aria-live="polite">{summary(shown, choices)}</p>
{/if}

<style>
  .list {
    max-height: 50vh;
    display: flex;
    flex-direction: column;
    margin: 0 0 0.5rem;
  }
  .head {
    display: grid;
    grid-template-columns: minmax(0, 1fr) repeat(var(--cols), 5.5rem);
    column-gap: 0.5rem;
    align-items: end;
    padding-bottom: 0.25rem;
  }
  .col {
    display: flex;
    flex-direction: column;
    align-items: center;
    font-size: var(--font-small);
  }
  .all {
    padding: 0 0.375rem;
    font-size: var(--font-small);
  }
  .rows {
    display: grid;
    grid-template-columns: fit-content(11.25rem) minmax(0, 1fr) repeat(var(--cols), 5.5rem);
    column-gap: 0.5rem;
    align-content: start;
    overflow-y: auto;
    min-height: 0;
  }
  .live {
    position: absolute;
    width: 1px;
    height: 1px;
    margin: -1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
</style>
