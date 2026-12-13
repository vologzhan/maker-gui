<script lang="ts">
  import { TEXT, actionTitle } from '../dictionary'
  import type { LinkCell } from './ChoiceList.svelte'

  let {
    id,
    cells,
    marks = [],
    usedBy = [],
    kind,
    depth = 0,
    parent = null,
    columns,
    actions,
    value,
    onpick,
  }: {
    id: string
    cells: LinkCell[]
    marks?: string[]
    usedBy?: string[]
    kind: string
    depth?: number
    parent?: string | null
    columns: string[]
    actions: string[]
    value: string
    onpick: (action: string) => void
  } = $props()

  const label = $derived(cells.map((c) => (c.caption ? TEXT.captioned(c.caption, c.value) : c.value)).join(', '))
</script>

<div class="row" role="radiogroup" aria-label={parent === null ? label : TEXT.linkedTo(label, parent)} style:--depth={depth}>
  {#each cells as cell, i (i)}
    {@const last = i === cells.length - 1}
    {@const marked = kind === 'table' ? i === 0 : last}
    <div class="text" class:first={i === 0} class:whole={cells.length === 1 && kind !== 'column'} class:second={cells.length === 1 && kind === 'column'}>
      <div class="name">
        <span class="value" class:kept={last && value === 'keep'} title={cell.value}>{#if cell.caption}<span class="caption">{cell.caption}:</span>{' '}{/if}{cell.value}</span>
        {#each marked ? marks : [] as mark (mark)}
          <span class="mark">{mark}</span>
        {/each}
      </div>
      {#if last && usedBy.length > 0}<div class="used">{TEXT.usedBy}: {usedBy.join(', ')}</div>{/if}
    </div>
  {/each}
  {#each columns as action (action)}
    <label class="cell">
      <input
        type="radio"
        name={id}
        value={action}
        checked={value === action}
        disabled={!actions.includes(action)}
        aria-label={actionTitle(action, kind)}
        onchange={() => onpick(action)}
      />
    </label>
  {/each}
</div>

<style>
  .row {
    display: grid;
    grid-column: 1 / -1;
    grid-template-columns: subgrid;
    align-items: center;
    min-height: var(--control-height);
  }
  .text {
    min-width: 0;
  }
  .first {
    padding-left: calc(var(--depth) * 1rem);
  }
  .whole {
    grid-column: 1 / 3;
  }
  .second {
    grid-column: 2;
  }
  .name {
    display: flex;
    align-items: baseline;
    gap: 0.375rem;
  }
  .value {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .kept {
    color: var(--muted);
    text-decoration: line-through;
  }
  .caption {
    color: var(--muted);
  }
  .used {
    font-size: var(--font-small);
    color: var(--muted);
    overflow-wrap: anywhere;
  }
  .mark {
    flex: none;
    font-size: var(--font-small);
    color: var(--muted);
  }
  .cell {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: var(--control-height);
    cursor: pointer;
  }
  .cell:has(input:disabled) {
    cursor: default;
    opacity: 0.4;
  }
</style>
