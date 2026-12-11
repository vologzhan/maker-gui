<script lang="ts">
  import { FIELD } from '../dictionary'
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'
  import Field from './Field.svelte'

  let {
    name,
    defaultName,
    missing = false,
    disabled = false,
    hideLabel = false,
    onsave,
  }: {
    name: string
    defaultName: boolean
    missing?: boolean
    disabled?: boolean
    hideLabel?: boolean
    onsave: (name: string) => Promise<unknown>
  } = $props()
</script>

<Field
  {hideLabel}
  label={FIELD.name}
  value={nameInput(defaultName, name)}
  placeholder={namePlaceholder(defaultName, name)}
  {missing}
  {disabled}
  onsave={(v) => (hasNameEdit(defaultName, v as string) ? onsave(v as string) : Promise.resolve())}
/>
