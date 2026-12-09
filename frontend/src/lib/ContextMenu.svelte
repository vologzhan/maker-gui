<script lang="ts">
  import type { MenuItem } from './actions'
  import { menuPosition } from './menuPosition'

  let {
    x,
    y,
    items,
    onpick,
    onclose,
  }: {
    x: number
    y: number
    items: MenuItem[]
    onpick: (item: MenuItem) => void
    onclose: () => void
  } = $props()

  // размер меню известен после отрисовки: сдвигаем его внутрь окна
  let menuEl: HTMLDivElement | undefined = $state()
  let size = $state({ width: 0, height: 0 })
  const pos = $derived(
    menuPosition({ x, y }, size, { width: window.innerWidth, height: window.innerHeight }),
  )

  $effect(() => {
    if (!menuEl) return
    void items // меню перемеряется при смене пунктов
    size = { width: menuEl.offsetWidth, height: menuEl.offsetHeight }
  })

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={onkeydown} />

<div class="backdrop" role="presentation" onpointerdown={onclose} oncontextmenu={(e) => { e.preventDefault(); onclose() }}>
  <div bind:this={menuEl} class="menu" role="menu" tabindex="-1" style:left="{pos.x}px" style:top="{pos.y}px" onpointerdown={(e) => e.stopPropagation()}>
    {#each items as item, i (i)}
      <button role="menuitem" class:danger={item.op === 'delete'} onclick={() => onpick(item)}>{item.label}</button>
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
    min-width: 180px;
    padding: 4px 0;
    background: #fff;
    border: 1px solid var(--border, #ccc);
    border-radius: 4px;
    box-shadow: 0 4px 12px rgb(0 0 0 / 0.15);
  }
  .menu button {
    display: block;
    width: 100%;
    border: none;
    background: none;
    padding: 6px 12px;
    text-align: left;
    font: inherit;
    cursor: pointer;
  }
  .menu button:hover {
    background: var(--selected, #dbe7ff);
  }
  .danger {
    color: var(--danger);
  }
</style>
