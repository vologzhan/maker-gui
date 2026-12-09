<script lang="ts">
  import { splitPathName } from './highlight'

  let { name }: { name: string } = $props()

  const parts = $derived(splitPathName(name))
</script>

<span class="path-name">{#each parts as part}<span class="pn-{part.kind}">{part.text}</span>{/each}</span>

<style>
  .pn-brace {
    color: var(--mk-tpl);
  }
  .pn-key {
    color: var(--mk-key);
    font-weight: 600;
  }
  .pn-name {
    color: var(--mk-name);
  }
</style>
