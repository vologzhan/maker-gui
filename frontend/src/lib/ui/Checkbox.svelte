<script lang="ts">
  let {
    checked,
    label,
    text,
    title,
    disabled = false,
    indeterminate = false,
    onchange,
  }: {
    checked: boolean
    label?: string
    text?: string
    title?: string
    disabled?: boolean
    indeterminate?: boolean
    onchange: (checked: boolean) => void
  } = $props()

  let input: HTMLInputElement | undefined = $state()

  $effect(() => {
    if (input) input.indeterminate = indeterminate
  })
</script>

{#snippet box()}
  <input bind:this={input} type="checkbox" aria-label={label} {checked} {disabled} onchange={(e) => onchange(e.currentTarget.checked)} />
{/snippet}

{#if text}
  <label class="checkbox" {title}>
    {@render box()}
    <span>{text}</span>
  </label>
{:else}
  {@render box()}
{/if}

<style>
  .checkbox {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
  }
  input {
    width: var(--checkbox-size);
    height: var(--checkbox-size);
    margin: 0;
  }
</style>
