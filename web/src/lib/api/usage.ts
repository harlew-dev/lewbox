import type { Usage } from '../../types/usage'
import { query, ref, request } from './client'

export function getUsage(
  org: string | undefined,
  filter: {
    from?: string
    to?: string
    granularity?: 'hour' | 'day'
  },
): Promise<Usage> {
  const search = query({ from: filter.from, to: filter.to, granularity: filter.granularity })
  if (org) {
    return request<Usage>(`/v0/organizations/${ref(org)}/usage${search}`)
  }
  return request<Usage>(`/v0/usage${search}`)
}
