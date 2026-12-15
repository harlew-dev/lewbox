import type { Sandbox, SandboxList, SandboxListQuery } from '../../types/sandbox'
import { query, ref, request, toPage, type PageBody } from './client'

// An empty workspace lists every workspace's sandboxes through the
// all-workspace route, for an instance admin.
export async function listSandboxes(
  org: string | undefined,
  filter: SandboxListQuery = {},
): Promise<SandboxList> {
  if (org) {
    return toPage(
      await request<PageBody<Sandbox>>(`/v0/organizations/${ref(org)}/sandboxes${query(filter)}`),
    )
  }
  return toPage(await request<PageBody<Sandbox>>(`/v0/sandboxes${query(filter)}`))
}

export function stopSandbox(org: string | undefined, sandbox: Pick<Sandbox, 'id' | 'region'>): Promise<Sandbox> {
  if (org) {
    return request<Sandbox>(
      `/v0/organizations/${ref(org)}/sandboxes/${ref(sandbox.id)}/stop${query({ region: sandbox.region })}`,
      { method: 'POST' },
    )
  }
  return request<Sandbox>(`/v0/sandboxes/${ref(sandbox.id)}/stop${query({ region: sandbox.region })}`, {
    method: 'POST',
  })
}

export function deleteSandbox(org: string | undefined, sandbox: Pick<Sandbox, 'id' | 'region'>): Promise<void> {
  if (org) {
    return request<void>(
      `/v0/organizations/${ref(org)}/sandboxes/${ref(sandbox.id)}${query({ region: sandbox.region })}`,
      { method: 'DELETE' },
    )
  }
  return request<void>(`/v0/sandboxes/${ref(sandbox.id)}${query({ region: sandbox.region })}`, {
    method: 'DELETE',
  })
}
