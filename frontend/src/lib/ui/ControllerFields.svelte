<script lang="ts">
  import { FIELD } from '../dictionary'
  import { fieldMessage, hasConfirm } from './fieldErrors'
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { renameItem, saveForm, writeChange } from '../actions'
  import { savedName } from '../savedName'
  import { controllerUpdate } from '../panel/requests'
  import type { TreeNode } from '../tree'
  import Field from '../panel/Field.svelte'
  import NameField from '../panel/NameField.svelte'
  import { CONTROLLER_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node, hideLabel = false }: { node: TreeNode; hideLabel?: boolean } = $props()

  const d = $derived(node.data as TreeController)
  const path = follower(CONTROLLER_PATH, () => d.name, () => d.path)

  const savePath = (value: string) =>
    saveForm(() => writeChange('controller', savedName(d), d.id, (version, choices) => controller.update({ ...controllerUpdate(d, { path: value }), version, choices })))
  const saveName = (name: string) => saveForm(() => renameItem(node, name))
</script>

<NameField {hideLabel} name={d.name} message={fieldMessage(node.errors, 'name')} oninput={path.input} review={hasConfirm(node.errors, 'name')} onsave={saveName} />
<Field
  {hideLabel}
  label={FIELD.path}
  value={path.target}
  message={fieldMessage(node.errors, 'path')}
  review={hasConfirm(node.errors, 'path')}
  onsave={(v) => savePath(v as string)}
/>
