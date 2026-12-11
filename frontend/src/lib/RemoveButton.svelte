<script lang="ts">
  import IconButton from './IconButton.svelte'
  import { removeLabel, type ItemKind } from './labels'
  import { icons } from './icons'

  let { kind, onclick }: { kind: ItemKind; onclick?: (event: MouseEvent) => void } = $props()
</script>

<IconButton icon={icons.trash} label={removeLabel(kind)} variant="danger" size="large" {onclick} />
