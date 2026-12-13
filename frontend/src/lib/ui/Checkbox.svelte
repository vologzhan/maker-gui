<script lang="ts">
  let {
    checked,
    label,
    text,
    title,
    disabled = false,
    onchange,
  }: {
    checked: boolean
    label?: string
    text?: string
    title?: string
    disabled?: boolean
    onchange: (checked: boolean) => void
  } = $props()
</script>

{#snippet box()}
  <input type="checkbox" aria-label={label} {checked} {disabled} onchange={(e) => onchange(e.currentTarget.checked)} />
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
