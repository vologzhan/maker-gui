<script lang="ts">
  import TextInput from './ui/TextInput.svelte'

  let {
    value,
    onsubmit,
    oncancel,
  }: {
    value: string
    onsubmit: (name: string) => void
    oncancel: () => void
  } = $props()

  function onkeydown(event: KeyboardEvent & { currentTarget: HTMLInputElement }) {
    if (event.key === 'Enter') {
      event.preventDefault()
      const name = event.currentTarget.value.trim()
      if (name === value) oncancel()
      else onsubmit(name)
    } else if (event.key === 'Escape') {
      event.preventDefault()
      oncancel()
    }
  }
</script>

<TextInput {value} autofocus {onkeydown} onblur={oncancel} onpointerdown={(e) => e.stopPropagation()} />
