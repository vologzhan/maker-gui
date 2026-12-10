<script lang="ts">
  import IconButton from './IconButton.svelte'
  import { addLabel, addText, type ItemKind } from './labels'
  import { icons } from './icons'

  /**
   * Плюс «+ <что>»: зелёный, 20px, толстая линия (TASK 4, FAQ 4). Видимый текст — имя вида
   * (addText, «+ Таблица») или text; title и aria-label — «Добавить <что>» или label.
   */
  let {
    kind,
    text,
    label,
    onclick,
  }: { kind: ItemKind; text?: string; label?: string; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.plus} label={label ?? addLabel(kind)} variant="add" size={20} strokeWidth={2.5} text={text ?? addText(kind)} {onclick} />
