<script lang="ts">
  import type { TreeController } from '../../api/response/tree'
  import { controller } from '../../api/controller/controller'
  import { saveForm } from '../actions'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { controllerUpdate } from './requests'

  let { node }: { node: TreeNode } = $props()

  const d = $derived(node.data as TreeController)
</script>

<div>
  <h2>Контроллер</h2>
  <Field
    label="Имя"
    value={d.name}
    missing={node.missing.includes('name')}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { name: v as string })))}
  />
  <Field
    label="Путь"
    value={d.path}
    onsave={(v) => saveForm(() => controller.update(controllerUpdate(d, { path: v as string })))}
  />
</div>
