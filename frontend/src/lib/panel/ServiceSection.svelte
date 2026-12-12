<script lang="ts">
  import type { Snippet } from 'svelte'
  import Message from '../ui/Message.svelte'
  import type { MenuGroup } from '../nodeActions'
  import ActionRow from './ActionRow.svelte'
  import SectionHeader from './SectionHeader.svelte'

  let {
    group,
    meta,
    error = '',
    children,
  }: {
    group: MenuGroup
    meta?: Snippet
    error?: string
    children: Snippet
  } = $props()
</script>

<div class="service-section">
  <SectionHeader level="h3" heading={group.title ?? ''} {meta} />
  <ActionRow {group} />
  {@render children()}
  {#if error}<Message pre text={error} />{/if}
</div>

<style>
  .service-section {
    margin: 8px 0 12px;
    font-size: var(--font-large);
  }
</style>
