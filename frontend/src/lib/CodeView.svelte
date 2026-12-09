<script lang="ts">
  import { highlightTemplate, languageFor } from './highlight'

  let { path, content }: { path: string; content: string } = $props()

  const html = $derived(highlightTemplate(content, path))
  const lineCount = $derived(content.split('\n').length - (content.endsWith('\n') ? 1 : 0) || 1)
  const language = $derived(languageFor(path))
</script>

<div class="code-view">
  <div class="meta">
    <span class="path">{path}</span>
    <span class="lang">{language}</span>
  </div>
  <div class="scroll">
    <div class="code">
      <pre class="gutter" aria-hidden="true">{#each { length: lineCount } as _, i}{i + 1}{'\n'}{/each}</pre>
      <!-- html собран из экранированного кода (highlight.js) и наших span-ов -->
      <pre class="hljs source"><code>{@html html}</code></pre>
    </div>
  </div>
</div>

<style>
  .code-view {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 16px;
    border-bottom: 1px solid var(--border);
    font-family: var(--mono);
    font-size: 13px;
  }
  .lang {
    color: var(--fg-muted);
    font-size: 12px;
  }
  .scroll {
    flex: 1;
    overflow: auto;
    min-height: 0;
  }
  .code {
    display: flex;
    min-width: max-content;
  }
  pre {
    margin: 0;
    padding: 12px 0;
    font-family: var(--mono);
    font-size: 13px;
    line-height: 1.55;
    tab-size: 4;
  }
  .gutter {
    position: sticky;
    left: 0;
    padding-left: 12px;
    padding-right: 12px;
    text-align: right;
    color: var(--fg-muted);
    background: var(--bg);
    border-right: 1px solid var(--border);
    user-select: none;
  }
  .source {
    flex: 1;
    padding-left: 16px;
    padding-right: 16px;
    background: transparent;
  }
</style>
