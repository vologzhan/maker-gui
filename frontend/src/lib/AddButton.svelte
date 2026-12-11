<script lang="ts">
  import IconButton from './IconButton.svelte'
  import { addLabel, addText, type ItemKind } from './labels'
  import { icons } from './icons'

  let {
    kind,
    text,
    label,
    onclick,
  }: { kind: ItemKind; text?: string; label?: string; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.plus} label={label ?? addLabel(kind)} variant="add" size="large" strokeWidth={2.5} text={text ?? addText(kind)} {onclick} />
