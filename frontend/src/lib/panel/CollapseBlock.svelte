<script lang="ts">
  import { untrack, type Snippet } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import { TEXT } from '../dictionary'
  import Icon from '../Icon.svelte'
  import { icons } from '../icons'
  import { rowClickOpens } from './rowClick'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'

  let { issueKey, head, actions, children }: { issueKey: string; head: Snippet; actions?: Snippet; children: Snippet } = $props()

  setIssueNode(untrack(() => issueKey))

  let open = $state(true)
  let headEl: HTMLDivElement | undefined = $state()

  function onrowclick(event: MouseEvent) {
    const target = event.target as Element
    const inHeadBand = headEl !== undefined && event.clientY <= headEl.getBoundingClientRect().bottom
    if (!inHeadBand || target.closest('.collapse-body, .backdrop') !== null) return
    const inControl = target.closest('input, select, button, a') !== null
    if (!rowClickOpens({ inActions: inControl, keyboard: false, selectedText: window.getSelection()?.toString() ?? '' })) return
    open = !open
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="collapse-row" data-row={issueKey} onclick={onrowclick}>
  <div class="collapse-block">
    <div class="collapse-head" bind:this={headEl}>
      <ControlRow>
        <ControlSlot>
          <button class="chevron" class:open aria-label={open ? TEXT.collapse : TEXT.expand} aria-expanded={open} onclick={() => (open = !open)}>
            <Icon icon={icons.chevron} size="small" />
          </button>
        </ControlSlot>
        {@render head()}
        {#if actions}<ControlSlot>{@render actions()}</ControlSlot>{/if}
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
  .collapse-row {
    margin-bottom: 8px;
  }
  .collapse-block {
    width: max-content;
    margin: 0 -8px;
    padding: 4px 8px;
    border-radius: 6px;
    font-size: var(--font-base);
  }
  .collapse-head {
    cursor: pointer;
  }
  .collapse-head :global(input[type='text']) {
    width: var(--input-width);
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
    margin: 4px 0 0 calc(var(--icon-base) + 4px);
    padding-left: 12px;
    border-left: 2px solid var(--badge);
    --field-gap: 0;
  }
  .collapse-body :global(.list-add) {
    margin: 2px 0 4px;
  }
  .collapse-body :global(th),
  .collapse-body :global(td) {
    padding-top: 2px;
    padding-bottom: 2px;
  }
</style>
