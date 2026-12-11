<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'

  let {
    text,
    label,
    role,
    disabled = false,
    onclick,
  }: { text: string; label: string; role?: string; disabled?: boolean; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.plus} {label} variant="add" size="large" strokeWidth={2.5} {text} {role} {disabled} {onclick} />
