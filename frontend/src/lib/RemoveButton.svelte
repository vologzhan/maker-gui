<script lang="ts">
  import IconButton from './IconButton.svelte'
  import { removeLabel, type ItemKind } from './labels'
  import { icons } from './icons'

  /** Корзина «Удалить <что>»: красная, 20px (TASK 3, 5). Подпись выводится из kind. */
  let { kind, onclick }: { kind: ItemKind; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.trash} label={removeLabel(kind)} variant="danger" size={20} {onclick} />
