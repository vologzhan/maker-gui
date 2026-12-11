<script lang="ts">
  import { FIELD, TEXT } from '../dictionary'
  import type { TreeEntity } from '../../api/response/tree'
  import { entity } from '../../api/controller/entity'
  import { saveForm } from '../actions'
  import Icon from '../Icon.svelte'
  import { icons } from '../icons'
  import type { TreeNode } from '../tree'
  import GoToField from '../ui/GoToField.svelte'
  import EntityColumns from './EntityColumns.svelte'
  import Field from './Field.svelte'
  import RemoveNodeButton from './RemoveNodeButton.svelte'
  import { nodeTarget } from './goTo'
  import { entityUpdate } from './requests'
  import { rowClickOpens } from './rowClick'

  let { node }: { node: TreeNode } = $props()

  const children = $derived(node.children)

  let collapsed = $state<Record<string, boolean>>({})

  function toggle(key: string) {
    collapsed[key] = !collapsed[key]
  }

  function onheadclick(event: MouseEvent, key: string) {
    const target = event.target as Element
    const inControl = target.closest('input, select, button, a') !== null
    if (!rowClickOpens({ inActions: inControl, keyboard: false, selectedText: window.getSelection()?.toString() ?? '' })) return
    toggle(key)
  }
</script>

{#each children as child (child.key)}
  {@const open = !collapsed[child.key]}
  {@const data = child.data as TreeEntity}
  <div class="entity">
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div class="entity-head" onclick={(e) => onheadclick(e, child.key)}>
      <button class="chevron" class:open aria-label={open ? TEXT.collapse : TEXT.expand} aria-expanded={open} onclick={() => toggle(child.key)}>
        <Icon icon={icons.chevron} size="small" />
      </button>
      <GoToField target={nodeTarget(child, TEXT.goToTable)}>
        <Field hideLabel label={FIELD.name} value={data.name} required onsave={(name) => saveForm(() => entity.update(entityUpdate(data, { name: name as string })))} />
      </GoToField>
      <RemoveNodeButton node={child} />
    </div>
    {#if open}
      <div class="tables">
        <EntityColumns node={child} />
      </div>
    {/if}
  </div>
{:else}
  <p class="hint">{TEXT.empty}</p>
{/each}

<style>
  .entity {
    width: max-content;
    min-width: calc(100% + 16px);
    margin: 0 -8px 8px;
    padding: 4px 8px;
    border-radius: 6px;
    font-size: var(--font-base);
  }
  .entity-head {
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
    --field-gap: 0;
  }
  .entity-head :global(input[type='text']) {
    width: var(--input-width);
    font-weight: 600;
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
  .tables {
    margin: 4px 0 0 calc(var(--icon-base) + 4px);
    padding-left: 12px;
    border-left: 2px solid var(--badge);
    --field-gap: 0;
  }
  .tables :global(.list-add) {
    margin: 2px 0 4px;
  }
  .tables :global(th),
  .tables :global(td) {
    padding-top: 2px;
    padding-bottom: 2px;
  }
</style>
