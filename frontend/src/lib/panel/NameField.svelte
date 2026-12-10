<script lang="ts">
  import { hasNameEdit, nameInput, namePlaceholder } from '../names'
  import Field from './Field.svelte'

  /**
   * Поле «Имя» узла с именем по умолчанию (FAQ 4): у default_name поле пустое, имя — серой
   * подсказкой; пустое поле у такого узла — не правка, onsave не вызывается.
   */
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
    /** Ячейка таблицы: подпись не выводится. */
    hideLabel?: boolean
    onsave: (name: string) => Promise<unknown>
  } = $props()
</script>

<Field
  {hideLabel}
  label="Имя"
  value={nameInput(defaultName, name)}
  placeholder={namePlaceholder(defaultName, name)}
  {missing}
  {disabled}
  onsave={(v) => (hasNameEdit(defaultName, v as string) ? onsave(v as string) : Promise.resolve())}
/>
