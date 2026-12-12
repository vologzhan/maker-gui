import type { TreeController, TreeGet, TreeService } from '../api/response/tree'
import { flatten, type TreeNode } from './tree'

export class ListOrder {
  private lists = new Map<string, string[]>()

  apply(data: TreeGet): TreeGet {
    return { ...data, services: this.keep('services:root', data.services).map((s) => this.service(s)) }
  }

  forget(node: TreeNode): void {
    for (const { key } of flatten([node])) {
      this.lists.delete(key)
      this.lists.delete(dtosKey(key))
    }
  }

  private service(s: TreeService): TreeService {
    return {
      ...s,
      entities: this.keep(`entities:${s.id}`, s.entities),
      controllers: this.keep(`controllers:${s.id}`, s.controllers).map((c) => this.controller(c)),
    }
  }

  private controller(c: TreeController): TreeController {
    const key = `controller:${c.id}`
    return { ...c, endpoints: this.keep(key, c.endpoints), dtos: this.keep(dtosKey(key), c.dtos) }
  }

  private keep<T extends { id: string }>(key: string, items: T[]): T[] {
    const places = new Map(this.lists.get(key)?.map((id, i) => [id, i]))
    const place = (item: T) => places.get(item.id) ?? places.size
    const kept = [...items].sort((a, b) => place(a) - place(b))
    this.lists.set(key, kept.map((item) => item.id))
    return kept
  }
}

function dtosKey(controllerKey: string): string {
  return `dtos/${controllerKey}`
}
