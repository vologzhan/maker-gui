<script lang="ts">
  import IconButton from '../IconButton.svelte'
  import { icons } from '../icons'
  import type { GoTarget } from './GoToField.svelte'

  let { target }: { target: GoTarget } = $props()
</script>

<IconButton
  icon={icons.goTo}
  label={'go' in target ? target.label : target.reason}
  variant="neutral"
  disabled={!('go' in target)}
  onclick={() => 'go' in target && target.go()}
/>
