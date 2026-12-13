<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import { TEXT } from '../dictionary'
  import { sectionDraftCreates } from '../nodeActions'
  import type { TreeNode } from '../tree'
  import ActionButton from '../ui/ActionButton.svelte'
  import CollapseList from '../ui/CollapseList.svelte'
  import DtoItemName from './DtoItemName.svelte'
  import FileDtos from './FileDtos.svelte'
  import ListAdd from './ListAdd.svelte'
  import PageHeader from './PageHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))
</script>

<div>
  <PageHeader {node} />
  <CollapseList {node} goToText={TEXT.goToFile}>
    {#snippet head(child)}<DtoItemName node={child} hideLabel />{/snippet}
    {#snippet body(child)}<FileDtos node={child} />{/snippet}
  </CollapseList>
  <ListAdd>
    {#each sectionDraftCreates(node) as action (action.text)}<ActionButton {action} />{/each}
  </ListAdd>
</div>
