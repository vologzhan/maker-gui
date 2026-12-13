<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'

  let {
    text,
    label,
    role,
    disabled = false,
    muted = false,
    onclick,
  }: { text: string; label: string; role?: string; disabled?: boolean; muted?: boolean; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.plus} {label} variant={muted ? 'muted' : 'add'} strokeWidth={2} {text} {role} {disabled} {onclick} />
