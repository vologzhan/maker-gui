<script lang="ts">
  let {
    value,
    onsubmit,
    oncancel,
  }: {
    value: string
    onsubmit: (name: string) => void
    oncancel: () => void
  } = $props()

  /** Фокус и выделение текста при появлении поля (без autofocus). */
  function focusOnMount(node: HTMLInputElement) {
    node.focus()
    node.select()
  }

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault()
      const name = (event.currentTarget as HTMLInputElement).value.trim()
      if (name === '' || name === value) oncancel()
      else onsubmit(name)
    } else if (event.key === 'Escape') {
      event.preventDefault()
      oncancel()
    }
  }
</script>

<input
  class="rename"
  {value}
  use:focusOnMount
  onkeydown={onkeydown}
  onblur={oncancel}
  onpointerdown={(e) => e.stopPropagation()}
/>

<style>
  .rename {
    font: inherit;
    padding: 1px 4px;
    min-width: 120px;
  }
</style>
