<script lang="ts">
  import Tree from './Tree.svelte'
  import PathName from './PathName.svelte'
  import type { FileEntry } from './render'

  let {
    items,
    selected,
    onselect,
    depth = 0,
  }: {
    items: FileEntry[]
    selected: string | null
    onselect: (path: string) => void
    depth?: number
  } = $props()

  // свёрнутые директории; по умолчанию всё раскрыто
  let collapsed = $state<Record<string, boolean>>({})
</script>

<ul class="tree">
  {#each items as item (item.path)}
    <li>
      {#if item.isDir}
        <button
          class="row dir"
          style:padding-left="{depth * 14 + 8}px"
          onclick={() => (collapsed[item.path] = !collapsed[item.path])}
          title={item.path}
        >
          <span class="chevron" class:closed={collapsed[item.path]}>▾</span>
          <PathName name={item.name} />
        </button>
        {#if !collapsed[item.path] && item.children.length}
          <Tree items={item.children} {selected} {onselect} depth={depth + 1} />
        {/if}
      {:else}
        <button
          class="row file"
          class:active={selected === item.path}
          style:padding-left="{depth * 14 + 22}px"
          onclick={() => onselect(item.path)}
          title={item.path}
        >
          <PathName name={item.name} />
        </button>
      {/if}
    </li>
  {/each}
</ul>

<style>
  .tree {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 4px;
    width: 100%;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
    padding-top: 3px;
    padding-bottom: 3px;
    padding-right: 8px;
    cursor: pointer;
    white-space: nowrap;
  }
  .row:hover {
    background: var(--bg-hover);
  }
  .row.active {
    background: var(--bg-active);
  }
  .dir {
    color: var(--fg-muted);
  }
  .chevron {
    display: inline-block;
    width: 10px;
    transition: transform 0.1s;
  }
  .chevron.closed {
    transform: rotate(-90deg);
  }
</style>
