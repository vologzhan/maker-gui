<script lang="ts">
  import { TEXT } from './dictionary'
  import { icons, type IconDef } from './icons'
  import Icon from './Icon.svelte'
  import InlineRename from './InlineRename.svelte'
  import type { TreeEntity, TreeService } from '../api/response/tree'
  import type { TreeNode } from './tree'
  import NodeName from './ui/NodeName.svelte'
  import StatusDot from './ui/StatusDot.svelte'
  import { composeStore } from './compose.svelte'
  import { migrationError, migrationOf } from './migration'
  import { dockerStatus } from './panel/compose'
  import { rowSummary } from './panel/rowSummary'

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
  const KIND_ICON: Partial<Record<TreeNode['kind'], IconDef>> = {
    services: icons.folder,
    service: icons.folder,
    api: icons.folder,
    controllers: icons.folder,
    entities: icons.folder,
    dtoSection: icons.folder,
    controller: icons.folder,
    entity: icons.letterT,
    endpoint: icons.letterC,
    dtoFile: icons.letterF,
    dto: icons.letterD,
    clients: icons.folder,
    client: icons.letterH,
  }
  const kindIcon = $derived(KIND_ICON[node.kind])
  const service = $derived(node.kind === 'service' ? (node.data as TreeService) : null)
  const docker = $derived(service?.has_docker ? dockerStatus(composeStore.of(node.id)) : null)
  const migration = $derived(service ? migrationOf(node) : null)
  const migrationFailed = $derived(service ? migrationError(node) !== undefined : false)
  const clientMark = $derived(node.kind === 'client' ? rowSummary(node).mark : '')
  const m2m = $derived(node.kind === 'entity' && (node.data as TreeEntity | null)?.m2m === true)
</script>

<div
  class="row"
  data-key={node.key}
  class:selected
  class:menu-open={menuOpen}
  style:--indent={`calc(${depth} * var(--tree-indent) + 0.25rem)`}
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
    <button class="chevron" class:open={expanded} aria-label={expanded ? TEXT.collapse : TEXT.expand} onclick={() => ontoggle(node)}>
      <Icon icon={icons.chevron} size="small" />
    </button>
  {:else}
    <span class="chevron-gap"></span>
  {/if}
  {#if renaming}
    <InlineRename value={node.name} onsubmit={(name) => onrename(node, name)} oncancel={oncancelrename} />
  {:else}
    <button class="label" onclick={() => onselect(node)}>
      {#if kindIcon}<span class="kind-icon"><Icon icon={kindIcon} strokeWidth={2} /></span>{/if}
      <span class="node-name" title={node.name}><NodeName {node} /></span>
      {#if template}<span class="badge">{template}</span>{/if}
      {#if m2m}<span class="tree-mark">{TEXT.m2mMark}</span>{/if}
      {#if clientMark}<span class="tree-mark">{clientMark}</span>{/if}
      {#if docker}<StatusDot {...docker} />{/if}
      {#if migration || migrationFailed}
        <span class="draft-mark" class:failed={migrationFailed} title={migrationFailed ? TEXT.migrationFailed : TEXT.newMigrationTitle}>{migration ? TEXT.newMigration : TEXT.migrationFailed}</span>
      {/if}
    </button>
  {/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    min-height: var(--tree-row-height);
    white-space: nowrap;
  }
  .row > :global(input) {
    flex: 1;
    min-width: 0;
  }
  .row.selected {
    background: var(--selected);
  }
  .row.menu-open {
    box-shadow: inset 0 0 0 1px var(--accent);
  }
  .chevron,
  .chevron-gap {
    flex: none;
    box-sizing: content-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    align-self: stretch;
    width: var(--icon-base);
    border: none;
    background: none;
    padding: 0 0 0 var(--indent);
  }
  .chevron {
    cursor: pointer;
  }
  .chevron :global(svg) {
    transition: transform 0.1s;
  }
  .chevron.open :global(svg) {
    transform: rotate(90deg);
  }
  .node-name {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    padding-bottom: 0.25rem;
    margin-bottom: -0.25rem;
  }
  .label > :global(:not(.node-name)) {
    flex: none;
  }
  .label {
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 0.375rem;
    border: none;
    background: none;
    padding: 0.125rem 0.25rem 0.125rem 0.125rem;
    font: inherit;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }
  .kind-icon {
    display: inline-flex;
    margin-right: -0.125rem;
    color: var(--muted);
  }
  .badge {
    font-size: var(--font-small);
    padding: 0 0.3125rem;
    border-radius: 3px;
    background: var(--badge);
  }
  .tree-mark {
    font-size: var(--font-small);
    color: var(--muted);
  }
  .label > .draft-mark {
    flex: 0 1000 auto;
    min-width: 1rem;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: var(--font-small);
    color: var(--warn);
  }
  .draft-mark.failed {
    color: var(--danger);
  }
</style>
