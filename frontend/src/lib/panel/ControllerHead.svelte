<script lang="ts">
  import { FIELD } from '../dictionary'
  import { fieldMessage } from '../ui/fieldErrors'
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { saveForm } from '../actions'
  import { type TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { controllerUpdate } from './requests'
  import { CONTROLLER_PATH } from '../follow'
  import { follower } from '../follow.svelte'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
  const path = follower(CONTROLLER_PATH, () => d.name, () => d.path)
</script>

<span class="name">
  <Field
    hideLabel
    label={FIELD.name}
    value={d.name}
    message={fieldMessage(node.errors, 'name')}
    oninput={path.input}
    onsave={(name) => saveForm(() => controller.update(controllerUpdate(d, { name: name as string })))}
  />
</span>
<Field hideLabel label={FIELD.path} value={path.target} message={fieldMessage(node.errors, 'path')} onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))} />

<style>
  .name :global(input[type='text']) {
    font-weight: 600;
  }
</style>
