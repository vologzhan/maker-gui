<script module lang="ts">
  import type { Entity } from '../dictionary'

  export type RemovedPart = { kind: Entity; names: string[] }
</script>

<script lang="ts">
  import { ENTITY, TEXT } from '../dictionary'

  let { phrase, parts = [] }: { phrase: string; parts?: RemovedPart[] } = $props()

  let open = $state(false)
</script>

{#if phrase}
  <p>{phrase}</p>
{/if}
{#if parts.length > 0}
  <button type="button" class="toggle" aria-expanded={open} onclick={() => (open = !open)}>
    {open ? TEXT.hideNames : TEXT.showNames}
  </button>
  {#if open}
    <div class="names">
      {#each parts as part (part.kind)}
        <p class="kind">{ENTITY[part.kind].many}</p>
        <ul>
          {#each part.names as name, i (i)}
            <li>{name}</li>
          {/each}
        </ul>
      {/each}
    </div>
  {/if}
{/if}

<style>
  p {
    margin: 0 0 12px;
  }
  .toggle {
    margin: 0 0 12px;
    padding: 0;
    border: none;
    background: none;
    color: var(--accent, inherit);
    cursor: pointer;
    font: inherit;
    font-size: var(--font-small);
  }
  .names {
    max-height: 30vh;
    overflow-y: auto;
    margin: 0 0 12px;
  }
  .kind {
    margin: 0;
    font-size: var(--font-small);
    color: var(--muted, inherit);
  }
  ul {
    margin: 0 0 8px;
    padding-left: 18px;
  }
</style>
