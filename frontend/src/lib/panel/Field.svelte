<script lang="ts">
  import { untrack } from 'svelte'
  import { adoptIncoming, autosave, commitPolicy, type FieldKind } from '../autosave'
  import { reportSaveError } from '../actions'

  type Value = string | boolean

  let {
    label,
    kind = 'text',
    value,
    options = [],
    optionLabel = (option: string) => option,
    placeholder = '',
    missing = false,
    /** Обязательное: пустое значение не сохраняется, пока не введут значение (№21). */
    required = false,
    warning = '',
    disabled = false,
    hideLabel = false,
    oninput,
    onsave,
  }: {
    label: string
    kind?: FieldKind
    value: Value
    options?: string[]
    /** Подпись варианта select; значение варианта не меняется. */
    optionLabel?: (option: string) => string
    /** Подсказка в пустом текстовом поле (имя по умолчанию). */
    placeholder?: string
    missing?: boolean
    required?: boolean
    /** Предупреждение: поле в жёлтой рамке, как незаполненное (missing), текст — под полем. */
    warning?: string
    disabled?: boolean
    /** Ячейка таблицы: подпись не выводится, label остаётся aria-label. */
    hideLabel?: boolean
    /** Ввод в текстовое поле до сохранения: от него сразу пересчитываются зависимые поля (follow.svelte.ts). */
    oninput?: (value: string) => void
    onsave: (value: Value) => Promise<unknown>
  } = $props()

  let local = $state<Value>(untrack(() => value))
  let saved = $state<Value>(untrack(() => value))
  let error = $state<string | null>(null)

  // Значение пришло извне (перечитано дерево, в том числе после 409) — см. adoptIncoming.
  $effect(() => {
    const adopted = adoptIncoming(untrack(() => saved), value)
    if (adopted) {
      local = adopted.value
      saved = adopted.value
      error = null
    }
  })

  /** Обязательное поле пусто: подсказка «не заполнено» и рамка, как у missing. */
  const emptyRequired = $derived(required && (local as unknown) === '')
  const needsValue = $derived(missing || emptyRequired)

  async function commit(next: Value, event: 'blur' | 'change') {
    if (commitPolicy(kind) !== event) return
    local = next
    const outcome = await autosave(saved, next, onsave, reportSaveError, required)
    saved = outcome.saved
    error = outcome.error
  }
</script>

<label class="field" class:missing={needsValue} class:invalid={error !== null} class:warned={warning !== ''} class:checkbox={kind === 'checkbox'}>
  {#if !hideLabel}
    <span class="title">
      {label}
      {#if needsValue}<span class="required">не заполнено</span>{/if}
    </span>
  {/if}
  {#if kind === 'checkbox'}
    <input
      type="checkbox"
      aria-label={label}
      checked={local as boolean}
      {disabled}
      onchange={(e) => commit(e.currentTarget.checked, 'change')}
    />
  {:else if kind === 'select'}
    <select {disabled} aria-label={label} value={local} onchange={(e) => commit(e.currentTarget.value, 'change')}>
      {#if !options.includes(local as string)}
        <!-- значения нет среди вариантов (пусто у черновика): select пуст, выбрать его нельзя -->
        <option value={local} disabled hidden></option>
      {/if}
      {#each options as option (option)}
        <option value={option}>{optionLabel(option)}</option>
      {/each}
    </select>
  {:else}
    <input
      type="text"
      aria-label={label}
      value={local}
      placeholder={placeholder || undefined}
      {disabled}
      oninput={(e) => {
        local = e.currentTarget.value
        oninput?.(local)
      }}
      onblur={(e) => commit(e.currentTarget.value, 'blur')}
      onkeydown={(e) => {
        if (e.key === 'Enter') e.currentTarget.blur()
      }}
    />
  {/if}
  {#if hideLabel && emptyRequired}<span class="required">не заполнено</span>{/if}
  {#if error}<span class="error">{error}</span>{/if}
  {#if warning}<span class="warning">{warning}</span>{/if}
</label>

<style>
  /* Поле всегда по верху своей строки: подпись под ним (ошибка, «не заполнено») не сдвигает ввод (FAQ 27). */
  .field {
    align-self: flex-start;
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: var(--field-gap, 12px);
    font-size: 13px;
  }
  .title {
    color: var(--label);
  }
  .required {
    margin-left: 6px;
    font-size: 11px;
    color: var(--warn, #b26a00);
  }
  input[type='text'],
  select {
    max-width: 360px;
  }
  /* Чекбокс: обёртка той же высоты, что текстовое поле; сам чекбокс по центру и крупнее (TASK 12). */
  .checkbox {
    flex-direction: row;
    align-items: center;
    justify-content: center;
    height: 26px;
  }
  .checkbox input[type='checkbox'] {
    width: 16px;
    height: 16px;
    margin: 0;
  }
  .missing input[type='text'],
  .missing select,
  .warned input[type='text'] {
    background: #fff4e0;
    border-color: var(--warn, #b26a00);
  }
  .invalid input[type='text'] {
    border-color: var(--danger);
    background: #fdecec;
  }
  .error {
    color: var(--danger);
  }
  .warning {
    font-size: 11px;
    color: var(--warn);
  }
</style>
