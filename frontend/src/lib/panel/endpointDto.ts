import { endpoint } from '../../api/controller/endpoint'
import { saveForm, writeLinked } from '../actions'
import type { TreeEndpoint, TreeService } from '../../api/response/tree'
import { TEXT } from '../dictionary'
import { createDialog } from '../createDialog.svelte'
import type { CreateRequest } from '../createDialog'
import { savedName, savedNodeName } from '../savedName'
import type { DtoSection, TreeNode } from '../tree'
import { ancestor } from './fieldRows'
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

export function endpointDtoRequest(endpointNode: TreeNode, section: DtoSection): CreateRequest {
  const service = ancestor(endpointNode, 'service')?.data as TreeService | undefined
  const controller = ancestor(endpointNode, 'controller')
  const files = (service ? (section === 'request' ? service.requests : service.responses) : []).map((f) => ({ id: f.id, name: savedName(f) }))
  return { kind: 'endpointDto', anchor: endpointNode, section, files, controllerName: controller ? savedNodeName(controller) : '' }
}

export function openEndpointDto(endpointNode: TreeNode, section: DtoSection): void {
  createDialog.request = endpointDtoRequest(endpointNode, section)
}
