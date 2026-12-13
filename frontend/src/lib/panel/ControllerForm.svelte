<script lang="ts">
  import { untrack } from 'svelte'
  import { setIssueNode } from '../issues.svelte'
  import { ENTITY } from '../dictionary'
  import SectionHeader from './SectionHeader.svelte'
  import { type TreeNode } from '../tree'
  import EndpointTable from './EndpointTable.svelte'
  import ControllerFields from '../ui/ControllerFields.svelte'
  import FormRow from '../ui/FormRow.svelte'
  import PageHeader from './PageHeader.svelte'

  let { node }: { node: TreeNode } = $props()

  setIssueNode(untrack(() => node.key))
</script>

<div>
  <PageHeader {node} />
  <FormRow><ControllerFields {node} /></FormRow>
  <SectionHeader level="h3" heading={ENTITY.endpoint.many} />
  <EndpointTable controller={node} />
</div>
