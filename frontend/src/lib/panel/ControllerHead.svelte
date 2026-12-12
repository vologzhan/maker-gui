<script lang="ts">
  import { FIELD } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { saveForm } from '../actions'
  import { type TreeNode } from '../tree'
  import Field from './Field.svelte'
  import HeadName from './HeadName.svelte'
  import { controllerUpdate } from './requests'
  import { CONTROLLER_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const path = follower(CONTROLLER_PATH, () => d.name, () => d.path)
</script>

<HeadName name={d.name} message={fieldMessage(node.errors, 'name')} oninput={path.input} onsave={(name) => saveForm(() => controller.update(controllerUpdate(d, { name })))} />
<Field hideLabel label={FIELD.path} value={path.target} message={fieldMessage(node.errors, 'path')} onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))} />
