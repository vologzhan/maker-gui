<script lang="ts">
  import AddButton from './AddButton.svelte'
  import ContextMenu from './ContextMenu.svelte'
  import { runCreate, serviceMenuItems, type CreateItem, type MenuItem } from './actions'
  import { treeStore } from './state.svelte'

  /** «+ Добавить сервис» со списком шаблонов под кнопкой (FAQ 2, 3). text — видимый текст (над деревом), без него — только иконка. */
  let { text }: { text?: string } = $props()

  let menu = $state<{ x: number; y: number; items: MenuItem[] } | null>(null)

  function openMenu(event: MouseEvent) {
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
    const items = serviceMenuItems(treeStore.templates)
    menu = items.length > 0 ? { x: rect.left, y: rect.bottom, items } : null
  }

  function pick(item: MenuItem) {
    menu = null
    void runCreate(item as CreateItem)
  }
</script>

<AddButton kind="service" {text} onclick={openMenu} />

{#if menu}
  <ContextMenu x={menu.x} y={menu.y} items={menu.items} onpick={pick} onclose={() => (menu = null)} />
{/if}
