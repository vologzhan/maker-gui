<script lang="ts">
  let { text, tone = 'error', pre = false }: { text: string; tone?: 'error' | 'warn'; pre?: boolean } = $props()
</script>

{#if pre}
  <pre class="message {tone}" role="alert">{text}</pre>
{:else}
  <span class="message {tone}" role={tone === 'error' ? 'alert' : undefined}>{text}</span>
{/if}

<style>
  .message {
    display: block;
    margin: 0;
    font-size: var(--font-small);
  }
  pre.message {
    white-space: pre-wrap;
  }
  .error {
    color: var(--danger);
  }
  .warn {
    color: var(--warn);
  }
</style>
