<script lang="ts">
  import IconButton from './IconButton.svelte'
  import { addLabel, type ItemKind } from './labels'
  import { icons } from './icons'

  /** Плюс «Добавить <что>»: зелёный, 20px, толстая линия (TASK 4, FAQ 4). Подпись выводится из kind. */
  let { kind, text, onclick }: { kind: ItemKind; text?: string; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.plus} label={addLabel(kind)} variant="add" size={20} strokeWidth={2.5} {text} {onclick} />
