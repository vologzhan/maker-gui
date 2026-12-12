<script lang="ts">
  import { FIELD } from '../dictionary'
  import Field from './Field.svelte'

  let {
    name,
    message = '',
    disabled = false,
    hideLabel = false,
    onsave,
  }: {
    name: string
    message?: string
    disabled?: boolean
    hideLabel?: boolean
    onsave: (name: string) => Promise<unknown>
  } = $props()
</script>

<Field
  {hideLabel}
  label={FIELD.name}
  value={name}
  {message}
  {disabled}
  onsave={(v) => onsave(v as string)}
/>
