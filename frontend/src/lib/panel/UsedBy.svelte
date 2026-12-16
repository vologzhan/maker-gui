<script lang="ts">
  import { TEXT } from '../dictionary'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'
  import GoToButton from '../ui/GoToButton.svelte'
  import NodeName from '../ui/NodeName.svelte'
  import SectionHeader from './SectionHeader.svelte'
  import { nodeTarget } from './goTo'
  import type { Usage } from '../tree'

  let { usages }: { usages: Usage[] } = $props()

  function goLabel(usage: Usage): string {
    switch (usage.node.kind) {
      case 'client':
        return TEXT.goToClient
      case 'entity':
        return TEXT.goToTable
      case 'endpoint':
        return TEXT.goToEndpoint
      default:
        return TEXT.goToDto
    }
  }
</script>

<SectionHeader level="h3" heading={TEXT.usedBy} />
{#each usages as usage (usage.label)}
  <ControlRow>
    <NodeName node={usage.node} label={usage.draft ? `${usage.label} (${TEXT.draftMark})` : usage.label} />
    <ControlSlot><GoToButton target={nodeTarget(usage.node, goLabel(usage))} /></ControlSlot>
  </ControlRow>
{:else}
  <p class="hint">{TEXT.notUsed}</p>
{/each}
