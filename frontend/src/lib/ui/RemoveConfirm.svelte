<script lang="ts">
  import RemoveButton from './RemoveButton.svelte'

  let { label, onclick }: { label: string; onclick: () => void } = $props()
</script>

<RemoveButton {label} onclick={() => onclick()} />
