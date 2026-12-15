import type { Region } from '../../types/region'
import { ref, request } from './client'

// Instance admins get every ready region. Anyone else gets the regions the
// workspace is subscribed to, with the plan and limits there.
export function listRegions(org?: string): Promise<{ data: Region[] }> {
  if (org) {
    return request<{ data: Region[] }>(`/v0/organizations/${ref(org)}/regions`)
  }
  return request<{ data: Region[] }>('/v0/regions')
}
