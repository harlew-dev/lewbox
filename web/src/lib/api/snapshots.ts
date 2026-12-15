import type { Snapshot, SnapshotList, SnapshotListQuery } from '../../types/snapshot'
import { query, ref, request, toPage, type PageBody } from './client'

type SnapshotBody = PageBody<Snapshot> & {
  partial_nodes?: string[]
  summary?: SnapshotList['summary']
}

function shape(body: SnapshotBody): SnapshotList {
  return {
    ...toPage(body),
    partial_nodes: body.partial_nodes ?? [],
    summary: body.summary,
  }
}

// Without a workspace, every workspace's snapshots through the
// all-workspace route, for an instance admin.
export async function listSnapshots(org: string, filter: SnapshotListQuery = {}): Promise<SnapshotList> {
  if (org) {
    return shape(
      await request<SnapshotBody>(`/v0/organizations/${ref(org)}/snapshots${query(filter)}`),
    )
  }
  return shape(await request<SnapshotBody>(`/v0/snapshots${query(filter)}`))
}

export function deleteSnapshot(org: string | undefined, snapshot: Pick<Snapshot, 'name' | 'region'>): Promise<void> {
  if (org) {
    return request<void>(
      `/v0/organizations/${ref(org)}/snapshots/${ref(snapshot.name)}${query({ region: snapshot.region })}`,
      { method: 'DELETE' },
    )
  }
  return request<void>(`/v0/snapshots/${ref(snapshot.name)}${query({ region: snapshot.region })}`, {
    method: 'DELETE',
  })
}
