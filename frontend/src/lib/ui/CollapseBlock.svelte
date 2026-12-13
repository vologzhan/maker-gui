<script lang="ts">
  import { untrack, type Snippet } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import { TEXT } from '../dictionary'
  import Icon from '../Icon.svelte'
  import { icons } from '../icons'
  import { rowClickOpens } from '../panel/rowClick'
  import { openRows, rowFailed } from '../panel/openRows.svelte'
  import { rowSummary } from '../panel/rowSummary'
  import type { TreeNode } from '../tree'
  import ControlRow from './ControlRow.svelte'
  import ControlSlot from './ControlSlot.svelte'
  import NodeName from './NodeName.svelte'

  let { node, head, actions, children }: { node: TreeNode; head: Snippet; actions?: Snippet; children: Snippet } = $props()

  setIssueNode(untrack(() => node.key))

  const open = $derived(openRows.isOpen(node))
  const failed = $derived(rowFailed(node))
  const summary = $derived(rowSummary(node))
  let wasFailed: boolean | null = null
  let headEl: HTMLDivElement | undefined = $state()

  $effect(() => {
    const now = failed
    untrack(() => {
      if (now && (wasFailed === false || !openRows.touched(node))) openRows.set(node, true)
      wasFailed = now
    })
  })

  function toggle() {
    openRows.set(node, !open)
  }

  function onrowclick(event: MouseEvent) {
    const target = event.target as Element
    const inHeadBand = headEl !== undefined && event.clientY <= headEl.getBoundingClientRect().bottom
    if (!inHeadBand || target.closest('.collapse-body, .backdrop') !== null) return
    const inControl = target.closest('input, select, button, a') !== null
    if (!rowClickOpens({ inActions: inControl, keyboard: false, selectedText: window.getSelection()?.toString() ?? '' })) return
    toggle()
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="collapse-row" class:open data-row={node.key} onclick={onrowclick}>
  <div class="collapse-block">
    <div class="collapse-head" bind:this={headEl}>
      <ControlRow>
        <ControlSlot>
          <button class="chevron" class:open aria-label={open ? TEXT.collapse : TEXT.expand} aria-expanded={open} onclick={toggle}>
            <Icon icon={icons.chevron} size="small" />
          </button>
        </ControlSlot>
        {#if open}
          {@render head()}
        {:else}
          <div class="summary">
            <span class="summary-name" class:wide={summary.details === null} title={node.name}><NodeName {node} /></span>
            <span class="summary-mark">{summary.mark}</span>
            {#if summary.details !== null}<span class="summary-details" title={summary.details}>{summary.details}</span>{/if}
            <span class="summary-count" title={summary.count}>{summary.count}</span>
          </div>
        {/if}
        {#if actions}<div class="actions"><ControlSlot>{@render actions()}</ControlSlot></div>{/if}
      </ControlRow>
    </div>
    {#if open}
      <div class="collapse-body">
        {@render children()}
      </div>
    {/if}
  </div>
</div>

<style>
  .collapse-row.open {
    margin-bottom: 0.5rem;
  }
  .actions {
    flex: none;
    margin-left: auto;
  }
  .summary {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    min-height: var(--control-height);
  }
  .summary-name,
  .summary-mark,
  .summary-details,
  .summary-count {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .summary-name {
    flex: 0 1000 var(--field-max-width);
    min-width: 3rem;
    padding: 0.25rem 0;
    font-weight: 600;
  }
  .summary-name.wide {
    flex-basis: 28rem;
  }
  .summary-mark {
    flex: none;
    width: 2.5rem;
    font-size: var(--font-small);
    color: var(--muted);
  }
  .summary-details {
    flex: 1 1 0;
    min-width: 0;
  }
  .summary-count {
    flex: 0 1 9.5rem;
    min-width: 0;
    color: var(--muted);
  }
  @container panel (max-width: 40rem) {
    .summary-details {
      display: none;
    }
  }
  .collapse-block {
    margin: 0 -0.5rem;
    padding: 0.25rem 0.5rem;
    border-radius: 6px;
    font-size: var(--font-base);
  }
  .collapse-head {
    cursor: pointer;
  }
  .collapse-head :global(.field) {
    flex: 0 1 var(--field-max-width);
    min-width: 0;
  }
  .collapse-head :global(input[type='text']) {
    width: 100%;
  }
  .chevron {
    flex: none;
    display: inline-flex;
    width: var(--icon-base);
    height: var(--icon-base);
    align-items: center;
    justify-content: center;
    border: none;
    background: none;
    padding: 0;
    color: var(--muted);
    cursor: pointer;
  }
  .chevron :global(svg) {
    transition: transform 0.1s;
  }
  .chevron.open :global(svg) {
    transform: rotate(90deg);
  }
  .collapse-body {
    margin: 0.25rem 0 0 calc(var(--icon-base) + 0.25rem);
    padding-left: 0.75rem;
    border-left: 2px solid var(--badge);
    --field-gap: 0;
  }
  .collapse-body :global(.list-add) {
    margin: 0.125rem 0 0.25rem;
  }
  .collapse-body :global(th),
  .collapse-body :global(td) {
    padding-top: 0.125rem;
    padding-bottom: 0.125rem;
  }
</style>
