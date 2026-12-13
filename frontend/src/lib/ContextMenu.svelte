<script lang="ts">
  import type { MenuItem } from './actions'
  import type { MenuGroup } from './nodeActions'
  import { menuPosition } from './menuPosition'
  import { TEXT } from './dictionary'
  import ActionButton from './ui/ActionButton.svelte'

  let {
    x,
    y,
    groups,
    onpick,
    onclose,
  }: {
    x: number
    y: number
    groups: MenuGroup[]
    onpick: (item: MenuItem) => void
    onclose: () => void
  } = $props()

  let menuEl: HTMLDivElement | undefined = $state()
  let size = $state({ width: 0, height: 0 })
  const pos = $derived(
    menuPosition({ x, y }, size, { width: window.innerWidth, height: window.innerHeight }),
  )

  $effect(() => {
    if (!menuEl) return
    void groups
    size = { width: menuEl.offsetWidth, height: menuEl.offsetHeight }
  })

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={onkeydown} />

<div class="backdrop" role="presentation" onpointerdown={onclose} oncontextmenu={(e) => { e.preventDefault(); onclose() }}>
  <div bind:this={menuEl} class="menu" role="menu" tabindex="-1" style:left="{pos.x}px" style:top="{pos.y}px" onpointerdown={(e) => e.stopPropagation()}>
    {#if groups.length === 0}<div class="empty">{TEXT.noActions}</div>{/if}
    {#each groups as group, g (g)}
      {#if g > 0}<div class="separator" role="separator"></div>{/if}
      {#if group.title}<div class="title">{group.title}</div>{/if}
      {#each group.items as item, i (i)}
        <ActionButton action={item} role="menuitem" onclick={() => onpick(item)} />
      {/each}
    {/each}
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 20;
  }
  .menu {
    position: fixed;
    min-width: var(--menu-min-width);
    max-width: min(24rem, calc(100vw - 1rem));
    overflow-wrap: anywhere;
    padding: 0.25rem 0;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 4px;
    box-shadow: var(--shadow-menu);
  }
  .menu :global(button) {
    display: flex;
    justify-content: flex-start;
    width: 100%;
    border: none;
    border-radius: 0;
    background: none;
    padding: 0.375rem 0.75rem;
    text-align: left;
    font: inherit;
    cursor: pointer;
  }
  .menu :global(button:hover:not(:disabled)) {
    background: var(--selected);
  }
  .menu :global(button:disabled) {
    color: var(--muted);
    cursor: default;
  }
  .empty {
    padding: 0.375rem 0.75rem;
    color: var(--muted);
  }
  .separator {
    margin: 0.25rem 0;
    border-top: 1px solid var(--border);
  }
  .title {
    padding: 0.25rem 0.75rem 0.125rem;
    font-size: var(--font-small);
    color: var(--muted);
  }
</style>
