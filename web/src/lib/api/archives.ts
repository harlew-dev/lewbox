import type { RestoredArchive, Snapshot } from '../../types/snapshot'
import { ref, request } from './client'

export function getArchive(org: string | undefined, id: string): Promise<Snapshot> {
  if (org) {
    return request<Snapshot>(`/v0/organizations/${ref(org)}/archives/${ref(id)}`)
  }
  return request<Snapshot>(`/v0/archives/${ref(id)}`)
}

export function restoreArchive(org: string | undefined, id: string): Promise<RestoredArchive> {
  if (org) {
    return request<RestoredArchive>(`/v0/organizations/${ref(org)}/archives/${ref(id)}/restore`, { method: 'POST' })
  }
  return request<RestoredArchive>(`/v0/archives/${ref(id)}/restore`, { method: 'POST' })
}

export function deleteArchive(org: string | undefined, id: string): Promise<void> {
  if (org) {
    return request<void>(`/v0/organizations/${ref(org)}/archives/${ref(id)}`, { method: 'DELETE' })
  }
  return request<void>(`/v0/archives/${ref(id)}`, { method: 'DELETE' })
}
