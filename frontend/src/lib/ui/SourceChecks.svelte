<script lang="ts">
  import { untrack } from 'svelte'
  import Field from '../panel/Field.svelte'
  import { FIELD, SOURCE } from '../dictionary'
  import type { SourceFlags } from '../fieldType'
  import { SourceSave, type SourceChange } from '../sourceSave.svelte'
  import { messageText } from './fieldErrors'
  import Checkbox from './Checkbox.svelte'
  import ControlRow from './ControlRow.svelte'
  import Message from './Message.svelte'
  import ReviewButton from './ReviewButton.svelte'

  let {
    sources,
    header,
    hint,
    message = '',
    headerMessage = '',
    review = false,
    onsave,
  }: {
    sources: SourceFlags
    header: string
    hint: string
    message?: string
    headerMessage?: string
    review?: boolean
    onsave: (change: SourceChange) => Promise<unknown>
  } = $props()

  const save = new SourceSave(untrack(() => sources), () => ({ sources, onsave }))

  $effect(() => {
    const { from_path, from_header, from_body, from_query } = sources
    untrack(() => save.adopt({ from_path, from_header, from_body, from_query }))
  })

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
      <Checkbox text={label} checked={save.shown[flag]} onchange={(checked) => void save.toggle(flag, checked)} />
    {/each}
  </ControlRow>
  {#if sources.from_header}
    <Field hideLabel label={FIELD.header} value={header} placeholder={hint} message={headerMessage} onsave={(v) => save.saveHeader(v as string)} />
  {/if}
  {#if message !== ''}<Message text={messageText(message)} />{/if}
  {#if (message !== '' || headerMessage !== '') && review}<ReviewButton onclick={() => void save.review()} />{/if}
  {#if save.error}<Message text={save.error} />{/if}
</div>

<style>
  .sources {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }
</style>
