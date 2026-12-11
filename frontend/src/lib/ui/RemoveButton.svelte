<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'

  let { label, onclick }: { label: string; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.trash} {label} variant="danger" size="large" {onclick} />
