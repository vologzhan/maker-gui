<script lang="ts">
  let { text, warning = false, pre = false }: { text: string; warning?: boolean; pre?: boolean } = $props()
</script>

{#if pre}
  <pre class="message" class:warning role={warning ? undefined : 'alert'}>{text}</pre>
{:else}
  <span class="message" class:warning role={warning ? undefined : 'alert'}>{text}</span>
{/if}

<style>
  .message {
    display: block;
    margin: 0;
    overflow-wrap: anywhere;
    font-size: var(--font-small);
    color: var(--danger);
  }
  pre.message {
    white-space: pre-wrap;
  }
  .warning {
    color: var(--warn);
  }
</style>
