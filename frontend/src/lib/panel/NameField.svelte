<script lang="ts">
  import { FIELD } from '../dictionary'
  import Field from './Field.svelte'

  let {
    name,
    message = '',
    disabled = false,
    hideLabel = false,
    oninput,
    onsave,
  }: {
    name: string
    message?: string
    disabled?: boolean
    hideLabel?: boolean
    oninput?: (name: string) => void
    onsave: (name: string) => Promise<unknown>
  } = $props()
</script>

<Field
  {hideLabel}
  label={FIELD.name}
  value={name}
  {message}
  {disabled}
  {oninput}
  onsave={(v) => onsave(v as string)}
/>
