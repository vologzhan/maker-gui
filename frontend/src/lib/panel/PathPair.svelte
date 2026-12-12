<script lang="ts">
  import { FIELD } from '../dictionary'
  import TextInput from '../ui/TextInput.svelte'
  import Field from './Field.svelte'
  import ControlRow from '../ui/ControlRow.svelte'
  import ControlSlot from '../ui/ControlSlot.svelte'

  let {
    prefix,
    value,
    message = '',
    onsave,
  }: { prefix: string; value: string; message?: string; onsave: (value: string) => Promise<unknown> } = $props()
</script>

<ControlRow>
  <ControlSlot><TextInput disabled value={prefix} label={FIELD.groupPath} width={`calc(${prefix.length}ch + var(--input-chrome))`} /></ControlSlot>
  <div class="suffix">
    <Field hideLabel label={FIELD.path} {value} {message} onsave={(v) => onsave(v as string)} />
  </div>
</ControlRow>
