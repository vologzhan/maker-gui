<script module lang="ts">
  import type { Entity } from '../dictionary'

  export type RemovedPart = { kind: Entity; names: string[] }
</script>

<script lang="ts">
  import { plural, TEXT } from '../dictionary'

  let { phrase, parts = [] }: { phrase: string; parts?: RemovedPart[] } = $props()

  let open = $state<Partial<Record<Entity, boolean>>>({})
</script>

{#if phrase}
  <p class:lead={parts.length > 0}>{phrase}</p>
{/if}
{#if parts.length > 0}
  <div class="parts">
    {#each parts as part (part.kind)}
      {@const shown = open[part.kind] ?? false}
      {@const action = shown ? TEXT.hide : TEXT.show}
      <div class="row">
        <span>{plural(part.kind, part.names.length)}</span>
        <button type="button" class="toggle" aria-expanded={shown} aria-label={TEXT.namesOf(action, part.kind)} onclick={() => (open[part.kind] = !shown)}>
          {action}
        </button>
      </div>
      {#if shown}
        <ul>
          {#each part.names as name, i (i)}
            <li>{name}</li>
          {/each}
        </ul>
      {/if}
    {/each}
  </div>
{/if}

<style>
  p {
    margin: 0 0 0.75rem;
  }
  .lead {
    margin-bottom: 0.25rem;
  }
  .parts {
    margin: 0 0 0.75rem;
  }
  .row {
    display: flex;
    align-items: baseline;
    gap: 0.5rem;
    padding: 0.125rem 0;
  }
  .toggle {
    padding: 0;
    border: none;
    background: none;
    color: var(--accent, inherit);
    cursor: pointer;
    font: inherit;
    font-size: var(--font-small);
  }
  ul {
    max-height: 30vh;
    overflow-y: auto;
    margin: 0 0 0.5rem;
    padding-left: 1.125rem;
  }
</style>
