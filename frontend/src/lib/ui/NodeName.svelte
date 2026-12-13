<script lang="ts">
  import { TEXT } from '../dictionary'
  import { treeIssues } from '../issues.svelte'
  import type { TreeNode } from '../tree'

  let { node, label = node.name }: { node: TreeNode; label?: string } = $props()

  const issue = $derived(treeIssues.of(node.key))
</script>

<span class="name" class:draft={node.draft} class:issue-error={issue === 'error'} class:issue-warning={issue === 'warning'}>{label || TEXT.noName}</span>

<style>
  .issue-error,
  .issue-warning {
    text-decoration-line: underline;
    text-decoration-skip-ink: none;
    text-underline-offset: 3px;
  }
  .issue-error {
    text-decoration-style: wavy;
    text-decoration-color: var(--danger);
  }
  .issue-warning {
    text-decoration-style: dotted;
    text-decoration-thickness: 2px;
    text-decoration-color: var(--warn-line);
  }
  .draft {
    font-style: italic;
    opacity: 0.7;
  }
</style>
