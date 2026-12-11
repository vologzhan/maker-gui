<script lang="ts">
  import { FIELD } from '../dictionary'
  import TextInput from '../ui/TextInput.svelte'
  import Field from './Field.svelte'

  let { prefix, value, onsave }: { prefix: string; value: string; onsave: (value: string) => Promise<unknown> } = $props()
</script>

<div class="pair">
  <TextInput disabled value={prefix} label={FIELD.groupPath} width={`calc(${prefix.length}ch + var(--input-chrome))`} />
  <div class="suffix">
    <Field hideLabel label={FIELD.path} {value} onsave={(v) => onsave(v as string)} />
  </div>
</div>

<style>
  .pair {
    display: flex;
    align-items: flex-start;
    gap: 4px;
  }
</style>
