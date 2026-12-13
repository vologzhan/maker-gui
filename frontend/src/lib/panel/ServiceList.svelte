<script lang="ts">
  import { TEXT } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import CollapseList from '../ui/CollapseList.svelte'
  import NameField from './NameField.svelte'
  import SectionLinks from './SectionLinks.svelte'
  import TemplateField from './TemplateField.svelte'
  import { serviceUpdate } from './requests'

  let { node }: { node: TreeNode } = $props()
</script>

<CollapseList {node} goToText={TEXT.goToService}>
  {#snippet head(child)}
    {@const data = child.data as TreeService}
    <NameField hideLabel name={data.name} disabled={data.fixed} message={fieldMessage(data.errors, 'name')} onsave={(name) => saveForm(() => service.update(serviceUpdate(data, { name })))} />
    <TemplateField node={child} />
  {/snippet}
  {#snippet body(child)}<SectionLinks service={child} />{/snippet}
</CollapseList>
