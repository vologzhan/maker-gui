<script lang="ts">
  import NameField from './NameField.svelte'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import type { TreeNode } from '../tree'
  import { renameItem, saveForm } from '../actions'

  let { node, hideLabel = false }: { node: TreeNode; hideLabel?: boolean } = $props()
</script>

<NameField {hideLabel} name={node.name} message={fieldMessage(node.errors, 'name')} review={hasConfirm(node.errors, 'name')} onsave={(name) => saveForm(() => renameItem(node, name))} />
