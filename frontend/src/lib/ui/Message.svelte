<script lang="ts">
  let { text, warning = false, pre = false, hint = false }: { text: string; warning?: boolean; pre?: boolean; hint?: boolean } = $props()
</script>

{#if pre}
  <pre class="message" class:warning role={warning ? undefined : 'alert'}>{text}</pre>
{:else if hint}
  <span class="message hint">{text}</span>
{:else}
  <span class="message" class:warning role={warning ? undefined : 'alert'}>{text}</span>
{/if}

<style>
  .message {
    display: block;
    margin: 0;
    font-size: var(--font-small);
    color: var(--danger);
  }
  pre.message {
    white-space: pre-wrap;
  }
  .warning {
    color: var(--warn);
  }
  .hint {
    color: var(--muted);
  }
</style>
