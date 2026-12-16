<script lang="ts">
  import Field from '../panel/Field.svelte'
  import { TEXT } from '../dictionary'
  import ControlRow from './ControlRow.svelte'
  import ControlSlot from './ControlSlot.svelte'
  import GoToButton from './GoToButton.svelte'
  import type { GoTarget } from './GoToField.svelte'
  import { allowDtoPick, NEW_DTO } from './newDto'
  import type { SelectGroup } from './selectGroup'

  let {
    label,
    value,
    groups,
    target,
    message = '',
    hideLabel = false,
    oncreate,
    none = false,
    review = false,
    onsave,
  }: {
    label: string
    value: string
    groups: SelectGroup[]
    target: GoTarget
    message?: string
    hideLabel?: boolean
    oncreate?: () => void
    none?: boolean
    review?: boolean
    onsave: (value: string) => Promise<unknown>
  } = $props()
</script>

<ControlRow>
  <Field
    {label}
    {hideLabel}
    kind="select"
    {groups}
    options={[...(none ? [''] : []), ...(oncreate ? [NEW_DTO] : [])]}
    optionLabel={(option) => (option === '' ? TEXT.noneDto : TEXT.createDto)}
    confirm={oncreate ? async (next) => allowDtoPick(next as string, oncreate) : undefined}
    {value}
    {message}
    {review}
    onsave={(v) => onsave(v as string)}
  />
  <ControlSlot labeled={!hideLabel}><GoToButton {target} /></ControlSlot>
</ControlRow>
