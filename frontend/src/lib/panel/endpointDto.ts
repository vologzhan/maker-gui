import { endpoint } from '../../api/controller/endpoint'
import { saveForm, writeLinked } from '../actions'
import type { TreeClient, TreeEndpoint, TreeService } from '../../api/response/tree'
import { TEXT } from '../dictionary'
import { createDialog } from '../createDialog.svelte'
import type { CreateRequest } from '../createDialog'
import { savedName, savedNodeName } from '../savedName'
import type { DtoSection, TreeNode } from '../tree'
import { ancestor, apiArea } from './fieldRows'
import { dtoChange, endpointUpdate } from './requests'

export function saveEndpointDto(d: TreeEndpoint, section: DtoSection, id: string) {
  return saveForm(() =>
    writeLinked(
      (version, choices) => endpoint.update({ ...endpointUpdate(d, dtoChange(section, id)), version, choices }),
      () => ({ title: TEXT.changeDtoTitle, text: '', confirmLabel: TEXT.change }),
      d.id,
    ),
  )
}

export function endpointDtoRequest(endpointNode: TreeNode, section: DtoSection): Extract<CreateRequest, { kind: 'endpointDto' }> {
  const area = apiArea(endpointNode)
  const data = area?.data as TreeService | TreeClient | undefined
  const files = (data ? (section === 'request' ? data.requests : data.responses) : []).map((f) => ({ id: f.id, name: savedName(f) }))
  const controller = ancestor(endpointNode, 'controller')
  const fixedFile = area?.kind === 'client' ? (files[0]?.id ?? null) : null
  return { kind: 'endpointDto', anchor: endpointNode, section, files, controllerName: controller ? savedNodeName(controller) : '', fixedFile }
}

export function openEndpointDto(endpointNode: TreeNode, section: DtoSection): void {
  createDialog.request = endpointDtoRequest(endpointNode, section)
}
