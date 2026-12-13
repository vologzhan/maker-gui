<script module lang="ts">
  import type { SourceFlags } from '../fieldType'

  export type SourceChange = Partial<SourceFlags & { header: string }>
</script>

<script lang="ts">
  import Field from '../panel/Field.svelte'
  import { FIELD, SOURCE } from '../dictionary'
  import { messageText } from './fieldErrors'
  import Checkbox from './Checkbox.svelte'
  import ControlRow from './ControlRow.svelte'
  import Message from './Message.svelte'

  let {
    sources,
    header,
    hint,
    message = '',
    headerMessage = '',
    onsave,
  }: {
    sources: SourceFlags
    header: string
    hint: string
    message?: string
    headerMessage?: string
    onsave: (change: SourceChange) => Promise<unknown>
  } = $props()

  const flags: { flag: keyof SourceFlags; label: string }[] = [
    { flag: 'from_path', label: SOURCE.path },
    { flag: 'from_header', label: SOURCE.header },
    { flag: 'from_body', label: SOURCE.body },
    { flag: 'from_query', label: SOURCE.query },
  ]
</script>

<div class="sources">
  <ControlRow gap="large">
    {#each flags as { flag, label } (flag)}
      <Checkbox text={label} checked={sources[flag]} onchange={(checked) => void onsave({ [flag]: checked })} />
    {/each}
  </ControlRow>
  {#if sources.from_header}
    <Field hideLabel label={FIELD.header} value={header} placeholder={hint} message={headerMessage} onsave={(v) => onsave({ header: v as string })} />
  {/if}
  {#if message !== ''}<Message text={messageText(message)} />{/if}
</div>

<style>
  .sources {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }
</style>
