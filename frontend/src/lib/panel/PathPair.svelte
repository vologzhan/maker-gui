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
    review = false,
    onsave,
  }: {
    prefix: string
    value: string
    message?: string
    review?: boolean
    onsave: (value: string) => Promise<unknown>
  } = $props()
</script>

<ControlRow>
  {#if prefix !== ''}
    <span class="prefix"><TextInput disabled value={prefix} label={FIELD.groupPath} width={`calc(${prefix.length}ch + var(--input-chrome))`} /></span>
  {/if}
  <div class="suffix">
    <Field hideLabel label={FIELD.path} {value} {message} {review} onsave={(v) => onsave(v as string)} />
  </div>
</ControlRow>

<style>
  .prefix {
    flex: 0 1 auto;
    min-width: 0;
    max-width: 50%;
  }
  .prefix :global(input:disabled) {
    max-width: 100%;
    text-overflow: ellipsis;
  }
  .suffix {
    flex: 1;
    min-width: 0;
  }
</style>
