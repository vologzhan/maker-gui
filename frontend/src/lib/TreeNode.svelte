<script lang="ts">
  import { icons } from './icons'
  import Icon from './Icon.svelte'
  import InlineRename from './InlineRename.svelte'
  import type { TreeEntity, TreeService } from '../api/response/tree'
  import type { TreeNode } from './tree'
  import { migrationOf } from './migration'

  let {
    node,
    depth,
    expanded,
    selected,
    menuOpen = false,
    renaming,
    onselect,
    ontoggle,
    oncontext,
    onrename,
    oncancelrename,
  }: {
    node: TreeNode
    depth: number
    expanded: boolean
    selected: boolean
    /** Контекстное меню открыто для этой строки: рамка, выделение не меняется (FAQ 3). */
    menuOpen?: boolean
    renaming: boolean
    onselect: (node: TreeNode) => void
    ontoggle: (node: TreeNode) => void
    oncontext: (node: TreeNode, event: MouseEvent) => void
    onrename: (node: TreeNode, name: string) => void
    oncancelrename: () => void
  } = $props()

  const template = $derived(node.kind === 'service' ? (node.data as TreeService).template : null)
  const hasChildren = $derived(node.children.length > 0)
  /** Таблица-связка: серая метка m2m (FAQ 41). */
  const m2m = $derived(node.kind === 'entity' && (node.data as TreeEntity | null)?.m2m === true)
</script>

<div
  class="row"
  data-key={node.key}
  class:selected
  class:menu-open={menuOpen}
  style:padding-left="{depth * 14 + 4}px"
  role="treeitem"
  tabindex="-1"
  aria-selected={selected}
  aria-expanded={hasChildren ? expanded : undefined}
  oncontextmenu={(e) => {
    e.preventDefault()
    e.stopPropagation()
    oncontext(node, e)
  }}
>
  {#if hasChildren}
    <button class="chevron" class:open={expanded} aria-label={expanded ? 'Свернуть' : 'Раскрыть'} onclick={() => ontoggle(node)}>
      <Icon icon={icons.chevron} size={12} />
    </button>
  {:else}
    <span class="chevron-gap"></span>
  {/if}
  {#if renaming}
    <InlineRename value={node.name} onsubmit={(name) => onrename(node, name)} oncancel={oncancelrename} />
  {:else}
    <button class="label" onclick={() => onselect(node)}>
      <span class="name" class:draft={node.draft}>{node.name}</span>
      {#if template}<span class="badge">{template}</span>{/if}
      {#if m2m}<span class="m2m-mark">m2m</span>{/if}
      {#if node.kind === 'service' && migrationOf(node)}<span class="draft-mark" title="Есть незафиксированная миграция">миграция</span>{/if}
      {#if node.draft}<span class="draft-mark" title="Черновик: не заполнено {node.missing.join(', ')}">черновик</span>{/if}
    </button>
  {/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: 2px;
    min-height: 24px;
    white-space: nowrap;
  }
  .row.selected {
    background: var(--selected, #dbe7ff);
  }
  .row.menu-open {
    box-shadow: inset 0 0 0 1px var(--accent, #4a7bd0);
  }
  .chevron,
  .chevron-gap {
    flex: none;
    width: 16px;
    height: 16px;
    border: none;
    background: none;
    padding: 0;
  }
  .chevron :global(svg) {
    transition: transform 0.1s;
  }
  .chevron.open :global(svg) {
    transform: rotate(90deg);
  }
  .label {
    display: flex;
    align-items: center;
    gap: 6px;
    border: none;
    background: none;
    padding: 2px 4px;
    font: inherit;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }
  .draft {
    font-style: italic;
    opacity: 0.7;
  }
  .badge {
    font-size: var(--font-small);
    padding: 0 5px;
    border-radius: 3px;
    background: var(--badge, #eee);
  }
  .m2m-mark {
    font-size: var(--font-small);
    color: #7a8190;
  }
  .draft-mark {
    font-size: var(--font-small);
    color: var(--warn, #b26a00);
  }
</style>
