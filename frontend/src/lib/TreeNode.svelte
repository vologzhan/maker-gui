<script lang="ts">
  import { TEXT } from './dictionary'
  import { icons, type IconDef } from './icons'
  import Icon from './Icon.svelte'
  import InlineRename from './InlineRename.svelte'
  import type { TreeEntity, TreeService } from '../api/response/tree'
  import type { TreeNode } from './tree'
  import StatusDot from './ui/StatusDot.svelte'
  import { composeStore } from './compose.svelte'
  import { migrationError, migrationOf } from './migration'
  import { dockerStatus } from './panel/compose'
  import { treeIssues } from './issues.svelte'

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
    controllers: icons.folder,
    entities: icons.folder,
    controller: icons.folder,
    entity: icons.letterT,
    endpoint: icons.letterC,
  }
  const kindIcon = $derived(KIND_ICON[node.kind])
  const issue = $derived(treeIssues.of(node.key))
  const service = $derived(node.kind === 'service' ? (node.data as TreeService) : null)
  const docker = $derived(service?.has_docker ? dockerStatus(composeStore.of(node.id)) : null)
  const migration = $derived(service ? migrationOf(node) : null)
  const migrationFailed = $derived(service ? migrationError(node) !== undefined : false)
  const m2m = $derived(node.kind === 'entity' && (node.data as TreeEntity | null)?.m2m === true)
</script>

<div
  class="row"
  data-key={node.key}
  class:selected
  class:menu-open={menuOpen}
  style:--indent={`calc(${depth} * var(--tree-indent) + 4px)`}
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
      <span class="name" class:draft={node.draft} class:issue-error={issue === 'error'} class:issue-warning={issue === 'warning'}>{node.name}</span>
      {#if template}<span class="badge">{template}</span>{/if}
      {#if m2m}<span class="m2m-mark">{TEXT.m2mMark}</span>{/if}
      {#if docker}<StatusDot {...docker} />{/if}
      {#if migration || migrationFailed}
        <span class="draft-mark" class:failed={migrationFailed} title={migrationFailed ? TEXT.migrationFailed : TEXT.newMigrationTitle}>{migration ? TEXT.newMigration : TEXT.migrationFailed}</span>
      {/if}
      {#if node.draft}<span class="draft-mark" title={TEXT.draftTitle(node.errors.map((e) => e.name).join(', '))}>{TEXT.draft}</span>{/if}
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
  .label {
    display: flex;
    align-items: center;
    gap: 6px;
    border: none;
    background: none;
    padding: 2px 4px 2px 2px;
    font: inherit;
    color: inherit;
    cursor: pointer;
    text-align: left;
  }
  .kind-icon {
    display: inline-flex;
    margin-right: -2px;
    color: var(--muted);
  }
  .issue-error,
  .issue-warning {
    text-decoration-line: underline;
    text-decoration-skip-ink: none;
    text-underline-offset: 3px;
  }
  .issue-error {
    text-decoration-style: wavy;
    text-decoration-color: var(--danger);
  }
  .issue-warning {
    text-decoration-style: dotted;
    text-decoration-thickness: 2px;
    text-decoration-color: var(--warn-line);
  }
  .draft {
    font-style: italic;
    opacity: 0.7;
  }
  .badge {
    font-size: var(--font-small);
    padding: 0 5px;
    border-radius: 3px;
    background: var(--badge);
  }
  .m2m-mark {
    font-size: var(--font-small);
    color: var(--muted);
  }
  .draft-mark {
    font-size: var(--font-small);
    color: var(--warn);
  }
  .draft-mark.failed {
    color: var(--danger);
  }
</style>
