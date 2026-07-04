// Shared TypeScript types. Mirror what the Go backend returns.

export type BlockType =
  | 'paragraph' | 'heading_1' | 'heading_2' | 'heading_3'
  | 'bulleted_list' | 'numbered_list' | 'todo'
  | 'code' | 'image' | 'divider' | 'quote' | 'callout' | 'toggle'

export interface Block {
  id: string
  page_id: string
  parent_id: string | null
  type: BlockType
  properties: Record<string, unknown>
  position: number
  created_at: string
  updated_at: string
}

export interface Page {
  id: string
  workspace_id: string
  title: string
  icon: string
  created_by: string
  created_at: string
}

export interface Workspace {
  id: string
  name: string
  role?: string
}

export interface User {
  id: string
  email: string
  name: string
}
