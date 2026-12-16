<script lang="ts">
  import type { TreeClient, TreeEndpoint } from '../../api/response/tree'
  import { FIELD } from '../dictionary'
  import { saveForm, writeEndpointSettings } from '../actions'
  import { optionalNumber, wholeNumberError } from '../clients'
  import { fieldMessage, hasConfirm } from '../ui/fieldErrors'
  import Field from './Field.svelte'

  let { method, client, kind, hideLabel = false }: { method: TreeEndpoint; client: TreeClient; kind: 'timeout_ms' | 'retries'; hideLabel?: boolean } = $props()

  const label = $derived(kind === 'timeout_ms' ? FIELD.timeout : FIELD.retries)
  const value = $derived(method[kind] === null ? '' : String(method[kind]))
  const placeholder = $derived(String(kind === 'timeout_ms' ? client.timeout_ms : client.retries))

  const save = (input: string | boolean) =>
    saveForm(() => writeEndpointSettings(method, kind === 'timeout_ms' ? { timeout_ms: optionalNumber(String(input)) } : { retries: optionalNumber(String(input)) }))
</script>

<Field {label} {hideLabel} {value} {placeholder} check={(text) => wholeNumberError(text, true)} message={fieldMessage(method.errors, kind)} review={hasConfirm(method.errors, kind)} onsave={save} />
