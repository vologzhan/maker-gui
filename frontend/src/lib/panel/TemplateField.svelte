<script lang="ts">
  import { FIELD, TEXT } from '../dictionary'
  import type { TreeService } from '../../api/response/tree'
  import { service } from '../../api/controller/service'
  import { saveForm } from '../actions'
  import ConfirmDialog from '../ConfirmDialog.svelte'
  import { treeStore } from '../state.svelte'
  import type { TreeNode } from '../tree'
  import Field from './Field.svelte'
  import { serviceUpdate } from './requests'
  import { templateLocked, templateNeedsConfirm, templateOptions } from './template'

  let { node }: { node: TreeNode } = $props()

  const data = $derived(node.data as TreeService)

  let answer = $state.raw<((ok: boolean) => void) | null>(null)

  function confirm(): Promise<boolean> {
    if (!templateNeedsConfirm(data)) return Promise.resolve(true)
    return new Promise((resolve) => (answer = resolve))
  }

  function close(ok: boolean) {
    answer?.(ok)
    answer = null
  }
</script>

<Field
  hideLabel
  label={FIELD.template}
  kind="select"
  options={templateOptions(treeStore.templates, data.template)}
  value={data.template}
  disabled={templateLocked(node) || answer !== null}
  {confirm}
  onsave={(template) => saveForm(() => service.update(serviceUpdate(data, { template: template as string })))}
/>
{#if answer}
  <ConfirmDialog
    title={TEXT.changeTemplateTitle}
    text={TEXT.changeTemplateText}
    confirmLabel={TEXT.change}
    onconfirm={() => close(true)}
    oncancel={() => close(false)}
  />
{/if}
