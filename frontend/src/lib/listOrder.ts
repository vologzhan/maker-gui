import type { TreeController, TreeDtoFile, TreeGet, TreeService } from '../api/response/tree'
import { flatten, nodeKey, type TreeNode } from './tree'

export class ListOrder {
  private lists = new Map<string, string[]>()

  apply(data: TreeGet): TreeGet {
    return { ...data, services: this.keep('services:root', data.services).map((s) => this.service(s)) }
  }

  forget(node: TreeNode): void {
    for (const { key } of flatten([node])) this.lists.delete(key)
  }

  private service(s: TreeService): TreeService {
    return {
      ...s,
      entities: this.keep(`entities:${s.id}`, s.entities),
      controllers: this.keep(`controllers:${s.id}`, s.controllers).map((c) => this.controller(c)),
      requests: this.keep(nodeKey('dtoSection', s.id, 'request'), s.requests).map((f) => this.file(f)),
      responses: this.keep(nodeKey('dtoSection', s.id, 'response'), s.responses).map((f) => this.file(f)),
    }
  }

  private controller(c: TreeController): TreeController {
    return { ...c, endpoints: this.keep(`controller:${c.id}`, c.endpoints) }
  }

  private file(f: TreeDtoFile): TreeDtoFile {
    return { ...f, dtos: this.keep(`dtoFile:${f.id}`, f.dtos) }
  }

  private keep<T extends { id: string }>(key: string, items: T[]): T[] {
    const places = new Map(this.lists.get(key)?.map((id, i) => [id, i]))
    const place = (item: T) => places.get(item.id) ?? places.size
    const kept = [...items].sort((a, b) => place(a) - place(b))
    this.lists.set(key, kept.map((item) => item.id))
    return kept
  }
}
