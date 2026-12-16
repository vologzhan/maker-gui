<script lang="ts">
  import { TEXT } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import type { TreeService } from '../../api/response/tree'
  import { renameService, saveForm } from '../actions'
  import { hasConfirm } from '../ui/fieldErrors'
  import type { TreeNode } from '../tree'
  import CollapseList from '../ui/CollapseList.svelte'
  import NameField from './NameField.svelte'
  import SectionLinks from './SectionLinks.svelte'
  import TemplateField from './TemplateField.svelte'

  let { node }: { node: TreeNode } = $props()

  const saveName = (data: TreeService, name: string) => saveForm(() => renameService(data, name))
</script>

<CollapseList {node} goToText={TEXT.goToService}>
  {#snippet head(child)}
    {@const data = child.data as TreeService}
    <NameField
      hideLabel
      name={data.name}
      disabled={data.fixed}
      message={fieldMessage(data.errors, 'name')}
      review={hasConfirm(data.errors, 'name')}
      onsave={(name) => saveName(data, name)}
    />
    <TemplateField node={child} />
  {/snippet}
  {#snippet body(child)}<SectionLinks node={child} />{/snippet}
</CollapseList>
