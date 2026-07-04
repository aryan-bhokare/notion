import { api } from './client'

interface OpResult { seq: number }

// Every block edit flows through this one function.
// op_type is one of: insert_block | update_block_property | move_block | delete_block
export function applyOperation(pageId: string, opType: string, payload: unknown): Promise<OpResult> {
  return api.post<OpResult>(`/pages/${pageId}/operations`, {
    op_type: opType,
    payload,
  })
}
