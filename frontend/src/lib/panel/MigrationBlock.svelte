<script lang="ts">
  import type { TreeService } from '../../api/response/tree'
  import { TEXT } from '../dictionary'
  import { migrationError } from '../migration'
  import { migrationGroup } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import ServiceSection from './ServiceSection.svelte'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeService)
  const migration = $derived(data.migration)
</script>

{#if data.has_migrations}
  <ServiceSection group={migrationGroup(node, false)} error={migrationError(node) ?? ''}>
    {#snippet meta()}{#if migration}<span class="hint">{migration.name}</span>{/if}{/snippet}
    {#if migration}
      <div class="sql">
        <span class="label">{TEXT.migrationUp}</span>
        <pre>{migration.up}</pre>
      </div>
      <div class="sql">
        <span class="label">{TEXT.migrationDown}</span>
        <pre>{migration.down}</pre>
      </div>
    {:else}
      <p class="hint">{TEXT.noMigration}</p>
    {/if}
  </ServiceSection>
{/if}

<style>
  .sql + .sql {
    margin-top: 0.375rem;
  }
  .label {
    font-size: var(--font-small);
    font-weight: 600;
    letter-spacing: 0.05em;
    color: var(--muted);
  }
  pre {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: var(--font-small);
    margin: 0.125rem 0 0;
    padding: 0.375rem 0.5rem;
    border-radius: 4px;
    background: var(--badge);
  }
</style>
