import { dto } from '../../api/controller/dto'
import { saveForm, writeLinked } from '../actions'
import { TEXT } from '../dictionary'
import { savedNodeName } from '../savedName'
import type { TreeNode } from '../tree'

export function moveBody(node: { id: string; name: string }, file: { id: string }): { id: string; name: string; file_id: string } {
  return { id: node.id, name: node.name, file_id: file.id }
}

export function saveDtoFile(node: TreeNode, file: TreeNode): Promise<void> {
  const name = savedNodeName(node)
  return saveForm(() =>
    writeLinked(
      (version, choices) => dto.update({ ...moveBody(node, file), version, choices }),
      () => ({ title: TEXT.moveDtoTitle(name, file.name), text: '', confirmLabel: TEXT.move }),
      node.id,
    ),
  )
}
