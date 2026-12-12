<script lang="ts">
  import { TEXT, actionTitle } from '../dictionary'

  let {
    id,
    label,
    marks = [],
    kind,
    depth = 0,
    parent = null,
    columns,
    actions,
    value,
    onpick,
  }: {
    id: string
    label: string
    marks?: string[]
    kind: string
    depth?: number
    parent?: string | null
    columns: string[]
    actions: string[]
    value: string
    onpick: (action: string) => void
  } = $props()
</script>

<div class="row" role="radiogroup" aria-label={parent === null ? label : TEXT.linkedTo(label, parent)} style:--depth={depth}>
  <div class="text">
    <div class="name">
      <span class="label" title={label}>{label}</span>
      {#each marks as mark (mark)}
        <span class="mark">{mark}</span>
      {/each}
    </div>
    {#if kind === 'table' && value === 'delete'}
      <span class="hint">{TEXT.deleteWholeTable}</span>
    {/if}
  </div>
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
    grid-template-columns: minmax(0, 1fr) repeat(var(--cols), 88px);
    align-items: center;
    column-gap: 8px;
    min-height: var(--control-height);
    padding-left: calc(var(--depth) * 16px);
  }
  .text {
    min-width: 0;
  }
  .name {
    display: flex;
    align-items: baseline;
    gap: 6px;
  }
  .label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mark {
    flex: none;
    font-size: var(--font-small);
    color: var(--muted);
  }
  .hint {
    display: block;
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
