<script lang="ts">
  import type { Snippet } from 'svelte'

  let { title, children }: { title: string; children: Snippet } = $props()
</script>

<div class="labeled-field">
  <span class="title">{title}</span>
  {@render children()}
</div>

<style>
  .labeled-field {
    display: flex;
    flex-direction: column;
    gap: var(--label-gap);
    margin-bottom: 0.75rem;
  }
  .title {
    color: var(--label);
  }
</style>
